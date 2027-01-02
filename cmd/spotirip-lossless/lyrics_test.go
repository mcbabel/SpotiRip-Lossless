package main

import "testing"

func syncedLyrics(lines ...lyricsLine) lyricsResponse {
	var response lyricsResponse
	response.Lyrics.SyncType = "LINE_SYNCED"
	response.Lyrics.Lines = lines
	return response
}

func TestLyricsContentSynced(t *testing.T) {
	content, extension := lyricsContent(syncedLyrics(
		lyricsLine{StartTimeMs: "250", Words: "I like the way you kiss me"},
		lyricsLine{StartTimeMs: "3650", Words: "I like the way you-, uh"},
		lyricsLine{StartTimeMs: "10660", Words: "Woman"},
	))
	want := "[00:00.25]I like the way you kiss me\n[00:03.65]I like the way you-, uh\n[00:10.66]Woman\n"
	if extension != ".lrc" || content != want {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
}

func TestLyricsContentKeepsBlankLines(t *testing.T) {
	content, extension := lyricsContent(syncedLyrics(
		lyricsLine{StartTimeMs: "0", Words: ""},
		lyricsLine{StartTimeMs: "1500", Words: "Line"},
	))
	want := "[00:00.00]\n[00:01.50]Line\n"
	if extension != ".lrc" || content != want {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
}

func TestLyricsContentUnsynced(t *testing.T) {
	var response lyricsResponse
	response.Lyrics.SyncType = "UNSYNCED"
	response.Lyrics.Lines = []lyricsLine{
		{StartTimeMs: "0", Words: "First"},
		{StartTimeMs: "0", Words: "Second"},
	}
	content, extension := lyricsContent(response)
	if extension != ".txt" || content != "First\nSecond\n" {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
}

func TestLyricsContentFallsBackToPlainText(t *testing.T) {
	content, extension := lyricsContent(syncedLyrics(
		lyricsLine{StartTimeMs: "250", Words: "First"},
		lyricsLine{StartTimeMs: "", Words: "Second"},
	))
	if extension != ".txt" || content != "First\nSecond\n" {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
	content, extension = lyricsContent(syncedLyrics(lyricsLine{StartTimeMs: "-1", Words: "First"}))
	if extension != ".txt" || content != "First\n" {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
}

func TestLyricsContentWithoutLyrics(t *testing.T) {
	if content, extension := lyricsContent(lyricsResponse{}); content != "" || extension != "" {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
	if content, extension := lyricsContent(syncedLyrics(lyricsLine{StartTimeMs: "0", Words: "  "})); content != "" || extension != "" {
		t.Fatalf("content = %q, extension = %q", content, extension)
	}
}

func TestLrcTimestamp(t *testing.T) {
	cases := map[int64]string{
		0:      "00:00.00",
		250:    "00:00.25",
		3650:   "00:03.65",
		59999:  "00:59.99",
		60000:  "01:00.00",
		600000: "10:00.00",
	}
	for milliseconds, want := range cases {
		if got := lrcTimestamp(milliseconds); got != want {
			t.Fatalf("lrcTimestamp(%d) = %q, want %q", milliseconds, got, want)
		}
	}
}
