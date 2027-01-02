package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	librespot "github.com/devgianlu/go-librespot"
	"github.com/devgianlu/go-librespot/ap"
	devicespb "github.com/devgianlu/go-librespot/proto/spotify/connectstate/devices"
	"github.com/devgianlu/go-librespot/session"
)

var errLogin = errors.New("Spotify login")

func openSession(ctx context.Context, options cliOptions) (*session.Session, *http.Client, error) {
	stored, exists, err := loadCredentials(options.CredentialPath)
	options.debug.Printf("session_start stored_credentials=%t", exists)
	if err != nil {
		return nil, nil, err
	}
	var auth any
	if exists {
		auth = session.StoredCredentials{Username: stored.Username, Data: stored.Data}
	} else {
		auth = session.DeviceAuthCredentials{OnCode: func(code *session.DeviceAuthCode) {
			if code != nil {
				status.login(code.VerificationUrl, code.UserCode)
			}
		}}
	}
	client := librespot.NewHttpClient()
	if options.debug != nil {
		client.Transport = &debugTransport{base: client.Transport, logger: options.debug}
	}
	sess, err := session.NewSessionFromOptions(ctx, &session.Options{
		Log:         &librespot.NullLogger{},
		DeviceType:  devicespb.DeviceType_COMPUTER,
		DeviceId:    stored.DeviceID,
		Credentials: auth,
		Client:      client,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errLogin, err)
	}
	if !exists {
		stored.Username = sess.Username()
		stored.Data = sess.StoredCredentials()
		if err := stored.save(options.CredentialPath); err != nil {
			sess.Close()
			return nil, nil, fmt.Errorf("saving credentials: %w", err)
		}
	}
	status.signedIn(sess.Username())
	lyricsAuth.configure(client, stored.DeviceID, sess.Username(), sess.StoredCredentials())
	// Consume only the country hint sent by the existing session. Some
	// sessions omit it or have already sent it by the time we subscribe.
	if options.wantsLossless() && sess.Accesspoint() != nil {
		packets := sess.Accesspoint().Receive(ap.PacketTypeCountryCode)
		go func() {
			defer market.signal()
			for {
				select {
				case packet, ok := <-packets:
					if !ok {
						return
					}
					status.setMarket(string(packet.Payload))
					return
				case <-ctx.Done():
					return
				}
			}
		}()
	} else {
		market.signal()
	}
	options.debug.Printf("session_authenticated")
	return sess, client, nil
}

// marketAwait bounds the wait for the country code at a decision point.
const marketAwait = 8 * time.Second

// marketSignal lets a decision point wait for the country code Spotify pushes
// shortly after the login.
type marketSignal struct {
	mu     sync.Mutex
	ready  chan struct{}
	done   bool
	waited bool
}

var market = marketSignal{ready: make(chan struct{})}

func (m *marketSignal) signal() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.done {
		return
	}
	m.done = true
	close(m.ready)
}

// await waits once per run for the country code.
func (m *marketSignal) await(timeout time.Duration) {
	m.mu.Lock()
	ready := m.ready
	waited := m.waited
	m.waited = true
	m.mu.Unlock()
	if waited {
		return
	}
	select {
	case <-ready:
	case <-time.After(timeout):
	}
}

func (m *marketSignal) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ready = make(chan struct{})
	m.done = false
	m.waited = false
}

type credentials struct {
	Username string `json:"username"`
	Data     []byte `json:"data"`
	DeviceID string `json:"device_id"`
}

func loadCredentials(path string) (*credentials, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		deviceID := make([]byte, 20)
		if _, err := rand.Read(deviceID); err != nil {
			return nil, false, err
		}
		return &credentials{DeviceID: hex.EncodeToString(deviceID)}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var stored credentials
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, false, fmt.Errorf("invalid credential file: %w", err)
	}
	return &stored, true, nil
}

func (c *credentials) save(path string) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
