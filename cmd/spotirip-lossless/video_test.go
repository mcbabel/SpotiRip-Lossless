package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestVideoEntityURI(t *testing.T) {
	payload, err := hex.DecodeString("0a88010a2473706f746966793a747261636b3a3743366937356d7a414f794a7a314b336e71674d417212600a1e0a14ab6742d3000053b765b0f6fcce5dc5da04a29575100018801420a00b0a1e0a14ab6742d3000052b765b0f6fcce5dc5da04a29575100218800a20d0050a1e0a14ab6742d3000053b765b0f6fcce5dc5da04a29575100418801420a00b")
	if err != nil {
		t.Fatal(err)
	}
	if got := videoEntityURI(payload); got != "spotify:track:7C6i75mzAOyJz1K3nqgMAr" {
		t.Fatalf("entity URI: got %q", got)
	}
	if got := videoEntityURI(nil); got != "" {
		t.Fatalf("empty payload: got %q", got)
	}
	if got := videoEntityURI([]byte{0x0a, 0x02, 0x08, 0x01}); got != "" {
		t.Fatalf("association without URI: got %q", got)
	}
	if got := videoEntityURI([]byte{0x12, 0x02, 0x08, 0x01}); got != "" {
		t.Fatalf("payload without association: got %q", got)
	}
}

func TestDownloadProfileResumesSegments(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	counts := make(map[string]int)
	var countsMu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		path := request.URL.Path
		countsMu.Lock()
		counts[path]++
		countsMu.Unlock()
		if path == "/seg-mp4-7-1" && fail.Load() {
			http.Error(writer, "temporary failure", http.StatusInternalServerError)
			return
		}
		switch path {
		case "/init-mp4-7":
			_, _ = writer.Write([]byte("I"))
		case "/seg-mp4-7-0":
			_, _ = writer.Write([]byte("0"))
		case "/seg-mp4-7-1":
			_, _ = writer.Write([]byte("1"))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	manifest := videoManifest{
		Contents:               []videoContent{{SegmentLength: 1, StartTimeMillis: 0, EndTimeMillis: 2000}},
		BaseURLs:               []string{server.URL},
		InitializationTemplate: "init-{{file_type}}-{{profile_id}}",
		SegmentTemplate:        "seg-{{file_type}}-{{profile_id}}-{{segment_timestamp}}",
	}
	profile := videoProfile{ID: 7, FileType: "mp4", MimeType: "video/mp4"}
	output := filepath.Join(t.TempDir(), "video.part")
	run := func() error {
		return downloadProfile(context.Background(), server.Client(), &manifest, profile, output, &sync.Mutex{})
	}
	if err := run(); err == nil {
		t.Fatal("expected the first download to fail")
	}
	segmentDir := fmt.Sprintf("%s.%d-%d.segments", output, profile.ID, 1)
	for _, name := range []string{"init.seg", "00000000.seg"} {
		info, err := os.Stat(filepath.Join(segmentDir, name))
		if err != nil || info.Size() == 0 {
			t.Fatalf("completed segment %s was not retained: %v", name, err)
		}
	}
	fail.Store(false)
	if err := run(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "I01" {
		t.Fatalf("segments assembled out of order: %q", data)
	}
	countsMu.Lock()
	defer countsMu.Unlock()
	if counts["/init-mp4-7"] != 1 || counts["/seg-mp4-7-0"] != 1 {
		t.Fatalf("completed segments were downloaded again: %+v", counts)
	}
	if counts["/seg-mp4-7-1"] < 2 {
		t.Fatalf("failed segment was not retried: %+v", counts)
	}
	if _, err := os.Stat(segmentDir); !os.IsNotExist(err) {
		t.Fatalf("segment directory was not cleaned up: %v", err)
	}
}

func TestVideoManifestEncryption(t *testing.T) {
	clear := videoManifest{Contents: []videoContent{{}}}
	infos, err := clear.encryptionInfos()
	if err != nil || len(infos) != 0 {
		t.Fatalf("clear manifest: %v, %d entries", err, len(infos))
	}
	if _, err := clear.encryption(); err == nil {
		t.Fatal("a manifest without Widevine must not resolve an encryption entry")
	}
	if _, err := (&videoManifest{}).encryptionInfos(); err == nil {
		t.Fatal("a manifest without media must fail")
	}
	entry := videoEncryptionInfo{KeySystem: "widevine", EncryptionScheme: "cenc/ctr", LicenseServerEndpoint: "/license", EncryptionData: "pssh"}
	manifestLevel := videoManifest{Contents: []videoContent{{}}, EncryptionInfos: []videoEncryptionInfo{entry}}
	if info, err := manifestLevel.encryption(); err != nil || info.EncryptionData != "pssh" {
		t.Fatalf("manifest level encryption: %v", err)
	}
	contentLevel := videoManifest{Contents: []videoContent{{EncryptionInfos: []videoEncryptionInfo{entry}}}}
	if info, err := contentLevel.encryption(); err != nil || info.EncryptionData != "pssh" {
		t.Fatalf("content level encryption: %v", err)
	}
}

func TestAcquireVideoKeys(t *testing.T) {
	clear := &videoManifest{Contents: []videoContent{{}}}
	keys, err := acquireVideoKeys(context.Background(), nil, clear, "")
	if err != nil || keys != nil {
		t.Fatalf("a clear manifest must not need a device file: %v", err)
	}
	protected := &videoManifest{Contents: []videoContent{{EncryptionInfos: []videoEncryptionInfo{{
		KeySystem:             "widevine",
		EncryptionScheme:      "cenc/ctr",
		LicenseServerEndpoint: "/license",
		EncryptionData:        "pssh",
	}}}}}
	if _, err := acquireVideoKeys(context.Background(), nil, protected, ""); err == nil || !strings.Contains(err.Error(), "--wvd") {
		t.Fatalf("a protected manifest must require a device file: %v", err)
	}
}
