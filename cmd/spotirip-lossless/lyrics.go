package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	librespot "github.com/devgianlu/go-librespot"
	"github.com/devgianlu/go-librespot/login5"
	pbdata "github.com/devgianlu/go-librespot/proto/spotify/clienttoken/data/v0"
	pbhttp "github.com/devgianlu/go-librespot/proto/spotify/clienttoken/http/v0"
	credentialspb "github.com/devgianlu/go-librespot/proto/spotify/login5/v3/credentials"
	"google.golang.org/protobuf/proto"
)

const (
	lyricsURL       = "https://spclient.wg.spotify.com/color-lyrics/v2/track/%s?format=json&vocalRemoval=false&market=from_token"
	clientTokenURL  = "https://clienttoken.spotify.com/v1/clienttoken"
	maxLyricsSize   = 1024 * 1024
	maxTokenSize    = 64 * 1024
	lineSyncedLyric = "LINE_SYNCED"
)

type lyricsLine struct {
	StartTimeMs string `json:"startTimeMs"`
	Words       string `json:"words"`
}

type lyricsResponse struct {
	Lyrics struct {
		SyncType string       `json:"syncType"`
		Lines    []lyricsLine `json:"lines"`
	} `json:"lyrics"`
}

type lyricsAccess struct {
	mu       sync.Mutex
	client   *http.Client
	deviceID string
	username string
	data     []byte
	token    string
	login    *login5.Login5
	failure  error
}

var lyricsAuth lyricsAccess

func (a *lyricsAccess) configure(client *http.Client, deviceID, username string, data []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.deviceID != deviceID || a.username != username || !bytes.Equal(a.data, data) {
		a.token, a.login = "", nil
	}
	a.client, a.deviceID, a.username, a.data = client, deviceID, username, data
	a.failure = nil
}

func (a *lyricsAccess) credentials(ctx context.Context) (string, string, *http.Client, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil || a.username == "" || len(a.data) == 0 {
		return "", "", nil, errors.New("no stored Spotify credentials")
	}
	if a.failure != nil {
		return "", "", nil, a.failure
	}
	if a.token == "" {
		token, err := requestClientToken(ctx, a.client, a.deviceID)
		if err != nil {
			a.failure = fmt.Errorf("client token: %w", err)
			return "", "", nil, a.failure
		}
		a.token = token
	}
	if a.login == nil {
		login := login5.NewLogin5(&librespot.NullLogger{}, a.client, a.deviceID, a.token)
		if err := login.Login(ctx, &credentialspb.StoredCredential{Username: a.username, Data: a.data}); err != nil {
			a.failure = fmt.Errorf("login: %w", err)
			return "", "", nil, a.failure
		}
		a.login = login
	}
	accessToken, err := a.login.AccessToken()(ctx, false)
	if err != nil {
		return "", "", nil, fmt.Errorf("access token: %w", err)
	}
	return accessToken, a.token, a.client, nil
}

func requestClientToken(ctx context.Context, client *http.Client, deviceID string) (string, error) {
	body, err := proto.Marshal(&pbhttp.ClientTokenRequest{
		RequestType: pbhttp.ClientTokenRequestType_REQUEST_CLIENT_DATA_REQUEST,
		Request: &pbhttp.ClientTokenRequest_ClientData{
			ClientData: &pbhttp.ClientDataRequest{
				ClientId:      librespot.ClientIdHex,
				ClientVersion: librespot.SpotifyLikeClientVersion(),
				Data: &pbhttp.ClientDataRequest_ConnectivitySdkData{
					ConnectivitySdkData: &pbdata.ConnectivitySdkData{
						DeviceId:             deviceID,
						PlatformSpecificData: librespot.GetPlatformSpecificData(),
					},
				},
			},
		},
	})
	if err != nil {
		return "", err
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if err := waitFor(ctx, time.Duration(attempt)*500*time.Millisecond+randomJitter(450*time.Millisecond)); err != nil {
				return "", err
			}
		}
		token, err := sendClientTokenRequest(ctx, client, body)
		if err == nil {
			return token, nil
		}
		lastErr = err
		if ctx.Err() != nil || !retryableError(err) {
			break
		}
	}
	return "", lastErr
}

func sendClientTokenRequest(ctx context.Context, client *http.Client, body []byte) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, clientTokenURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/x-protobuf")
	request.Header.Set("User-Agent", librespot.UserAgent())
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", &httpStatusError{StatusCode: response.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxTokenSize))
	if err != nil {
		return "", err
	}
	var parsed pbhttp.ClientTokenResponse
	if err := proto.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	if parsed.ResponseType != pbhttp.ClientTokenResponseType_RESPONSE_GRANTED_TOKEN_RESPONSE {
		return "", fmt.Errorf("unexpected client token response type %v", parsed.ResponseType)
	}
	return parsed.GetGrantedToken().Token, nil
}

func downloadLyrics(ctx context.Context, trackID librespot.SpotifyId, audioPath string) (string, error) {
	accessToken, clientToken, client, err := lyricsAuth.credentials(ctx)
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(lyricsURL, trackID.Base62()), nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)
	request.Header.Set("Client-Token", clientToken)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("App-Platform", "WebPlayer")
	request.Header.Set("User-Agent", librespot.UserAgent())
	response, err := doWithRetry(ctx, client, request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Spotify lyrics: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxLyricsSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxLyricsSize {
		return "", errors.New("Spotify lyrics response is too large")
	}
	var lyrics lyricsResponse
	if err := json.Unmarshal(data, &lyrics); err != nil {
		return "", fmt.Errorf("Spotify lyrics response: %w", err)
	}
	content, extension := lyricsContent(lyrics)
	if content == "" {
		return "", nil
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	path := strings.TrimSuffix(audioPath, filepath.Ext(audioPath)) + extension
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(content), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(temporary, path); err != nil {
		os.Remove(temporary)
		return "", err
	}
	return path, nil
}

func lyricsContent(lyrics lyricsResponse) (string, string) {
	lines := lyrics.Lyrics.Lines
	if len(lines) == 0 {
		return "", ""
	}
	var text strings.Builder
	for _, line := range lines {
		if strings.TrimSpace(line.Words) != "" {
			text.WriteString(line.Words)
			text.WriteString("\n")
		}
	}
	if text.Len() == 0 {
		return "", ""
	}
	if lyrics.Lyrics.SyncType != lineSyncedLyric {
		return text.String(), ".txt"
	}
	var synced strings.Builder
	for _, line := range lines {
		start, err := strconv.ParseInt(line.StartTimeMs, 10, 64)
		if err != nil || start < 0 {
			return text.String(), ".txt"
		}
		fmt.Fprintf(&synced, "[%s]%s\n", lrcTimestamp(start), line.Words)
	}
	return synced.String(), ".lrc"
}

func lrcTimestamp(milliseconds int64) string {
	return fmt.Sprintf("%02d:%02d.%02d", milliseconds/60000, milliseconds%60000/1000, milliseconds%1000/10)
}
