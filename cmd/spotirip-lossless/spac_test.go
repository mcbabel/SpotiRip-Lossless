package main

import (
	"bytes"
	"strings"
	"testing"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func spacSizes(size int) []byte {
	return []byte{byte(size)}
}

func spacPageBytes(flags byte, firstFrame int, frames [][]byte, prefix *byte) []byte {
	page := []byte(spacMagic)
	page = append(page, flags, byte(len(frames)))
	if flags&0x80 == 0 {
		page = append(page, byte((firstFrame+1)>>8), byte(firstFrame+1))
	}
	for _, frame := range frames {
		page = append(page, spacSizes(len(frame))...)
	}
	if flags&1 != 0 && prefix != nil {
		page = append(page, *prefix)
	}
	for _, frame := range frames {
		page = append(page, frame...)
	}
	return append(page, 0, 0, 0, 0)
}

func TestParseSpACFrames(t *testing.T) {
	prefix := byte(0x01)
	config := spacPageBytes(0x80, 0, [][]byte{{0x01, 0x02}, {0x03}}, nil)
	first := spacPageBytes(0x01, 0, [][]byte{{0xaa, 0xbb}, {0xcc}}, &prefix)
	second := spacPageBytes(0x00, 2, [][]byte{{0xdd, 0xee}}, nil)
	data := append(append(config, first...), second...)

	frames, err := parseSpAC(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := [][]byte{{0x01, 0xaa, 0xbb}, {0x01, 0xcc}, {0xdd, 0xee}}
	if len(frames) != len(want) {
		t.Fatalf("frames = %d, want %d", len(frames), len(want))
	}
	for index := range want {
		if !bytes.Equal(frames[index], want[index]) {
			t.Fatalf("frame %d = %x, want %x", index, frames[index], want[index])
		}
	}
}

func TestParseSpACRejectsOversizedFrame(t *testing.T) {
	page := spacPageBytes(0x00, 0, [][]byte{{0x01}}, nil)
	page[8] = 0xff
	if _, err := parseSpAC(page); err == nil {
		t.Fatal("a size table ending in 0xff was accepted")
	}
}

func TestParseSpACRejectsTruncatedPage(t *testing.T) {
	page := spacPageBytes(0x00, 0, [][]byte{{0x01, 0x02, 0x03}}, nil)
	if _, err := parseSpAC(page[:len(page)-2]); err == nil {
		t.Fatal("truncated page was accepted")
	}
	if _, err := parseSpAC([]byte("not a SpAC stream")); err == nil {
		t.Fatal("stream without frames was accepted")
	}
}

func TestWriteADTS(t *testing.T) {
	var output bytes.Buffer
	if err := writeADTS(&output, [][]byte{{0x01, 0x02, 0x03}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data := output.Bytes()
	if len(data) != 10 || data[0] != 0xff || data[1] != 0xf1 || data[2] != 0x5c {
		t.Fatalf("ADTS header = %x", data[:7])
	}
	if int(data[3]&3)<<11|int(data[4])<<3|int(data[5]>>5) != 10 {
		t.Fatalf("ADTS frame length is wrong: %x", data[3:6])
	}
}

func TestSpACFormatIsSelectable(t *testing.T) {
	if !supportedAudioFormat(metadatapb.AudioFile_AAC_24) || !isSpACAudioFormat(metadatapb.AudioFile_AAC_24) {
		t.Fatal("AAC_24 is not offered")
	}
	if supportedAudioFormat(metadatapb.AudioFile_AAC_48) || supportedAudioFormat(metadatapb.AudioFile_XHE_AAC_24) {
		t.Fatal("unverified AAC formats must not be offered")
	}
	if audioExtension(metadatapb.AudioFile_AAC_24) != ".m4a" {
		t.Fatal("AAC_24 must use the .m4a extension")
	}
	if err := candidateError("aac"); err == nil || !strings.Contains(err.Error(), "does not offer AAC") {
		t.Fatalf("unexpected error: %v", err)
	}
}
