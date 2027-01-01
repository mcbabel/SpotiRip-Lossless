package main

import (
	"bytes"
	"encoding/hex"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestLargeCoverURL(t *testing.T) {
	albumID, err := hex.DecodeString("ab67616d0000b273b694e89ba937dd2631ff584c")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	url, ok := largeCoverURL(albumID)
	if !ok || url != "https://i.scdn.co/image/ab67616d000082c1b694e89ba937dd2631ff584c" {
		t.Fatalf("url = %q, ok = %v", url, ok)
	}
	videoID, err := hex.DecodeString("ab6742d3000053b7b694e89ba937dd2631ff584c")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := largeCoverURL(videoID); ok {
		t.Fatal("a video image must not be rewritten")
	}
	if _, ok := largeCoverURL([]byte{1, 2, 3}); ok {
		t.Fatal("a short id must not be rewritten")
	}
}

func TestImageArea(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 8, 4))
	picture.Set(0, 0, color.White)
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, picture, nil); err != nil {
		t.Fatalf("encode: %v", err)
	}
	area, ok := imageArea(buffer.Bytes())
	if !ok || area != 32 {
		t.Fatalf("area = %d, ok = %v, want 32", area, ok)
	}
	if _, ok := imageArea([]byte("not an image")); ok {
		t.Fatal("garbage must not decode")
	}
}
