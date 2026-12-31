package main

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestReporterPlainText(t *testing.T) {
	var out, diagnostics bytes.Buffer
	r := reporter{out: &out, errOut: &diagnostics}
	r.login("https://example.org", "123")
	r.signedIn("test-user")
	r.formats([]string{"One", "Two"})
	r.summary(2, 1, 3)
	r.failure("Error:", "failed")
	const want = "Open this URL to sign in: https://example.org\nCode: 123\nSigned in as test-user\nAvailable audio formats:\n  1) One\n  2) Two\nDownloads completed: 2 succeeded, 1 failed, 3 not started\n"
	if out.String() != want || diagnostics.String() != "Error: failed\n" {
		t.Fatalf("out %q, err %q", out.String(), diagnostics.String())
	}
}

func TestReporterStructured(t *testing.T) {
	var out, diagnostics bytes.Buffer
	r := reporter{out: &out, errOut: &diagnostics, structured: true}
	r.login("https://example.org", "123")
	r.signedIn("test-user")
	r.formats([]string{"One", "Two"})
	r.saved(command.AudioSaved, "my file.ogg")
	r.summary(1, 0, 2)
	r.failure("Failure")
	if strings.Contains(out.String(), "test-user") || diagnostics.Len() != 0 {
		t.Fatal("unexpected output")
	}
	want := []command.Event{
		{Kind: command.Login, URL: "https://example.org", Code: "123"},
		{Kind: command.SignedIn},
		{Kind: command.ChooseFormat, Choices: []string{"One", "Two"}},
		{Kind: command.AudioSaved, Path: "my file.ogg"},
		{Kind: command.Summary, Succeeded: 1, NotStarted: 2},
		{Kind: command.Failure, Text: "Failure\n"},
	}
	dec := json.NewDecoder(&out)
	for _, expected := range want {
		var got command.Event
		if err := dec.Decode(&got); err != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("got %+v (%v), want %+v", got, err, expected)
		}
	}
	if err := dec.Decode(&command.Event{}); err != io.EOF {
		t.Fatal("unexpected trailing data")
	}
}

func TestReporterConcurrentProgress(t *testing.T) {
	var out bytes.Buffer
	r := reporter{out: &out, structured: true}
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() { r.progress("test", i) })
	}
	wg.Wait()
	dec := json.NewDecoder(&out)
	seen := map[int]bool{}
	for dec.More() {
		var ev command.Event
		if err := dec.Decode(&ev); err != nil || ev.Kind != command.Progress {
			t.Fatal("corrupt event", err)
		}
		seen[ev.Percent] = true
	}
	if len(seen) != 50 {
		t.Fatalf("received %d progress values", len(seen))
	}
}
