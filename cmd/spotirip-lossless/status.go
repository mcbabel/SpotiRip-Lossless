package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

// Each worker process has one output mode, chosen before any jobs start.
// Serialize whole events so concurrent jobs cannot interleave JSON records.
type reporter struct {
	mu          sync.Mutex
	out, errOut io.Writer
	structured  bool

	marketMu    sync.Mutex
	market      string
	missingFLAC bool
}

var status = reporter{out: os.Stdout, errOut: os.Stderr}

func (r *reporter) send(e command.Event, plain string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.structured {
		_ = json.NewEncoder(r.out).Encode(e)
		return
	}
	dst := r.out
	if e.Kind == command.Failure {
		dst = r.errOut
	}
	fmt.Fprint(dst, plain)
}

func (r *reporter) printf(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	r.send(command.Event{Kind: command.Message, Text: text}, text)
}

func (r *reporter) println(args ...any) {
	text := fmt.Sprintln(args...)
	r.send(command.Event{Kind: command.Message, Text: text}, text)
}

func (r *reporter) failure(args ...any) {
	text := fmt.Sprintln(args...)
	r.send(command.Event{Kind: command.Failure, Text: text}, text)
}

func (r *reporter) version(value string) {
	r.send(command.Event{Kind: command.Version, Text: value}, value+"\n")
}

func (r *reporter) login(url, code string) {
	r.send(command.Event{Kind: command.Login, URL: url, Code: code}, fmt.Sprintf("Open this URL to sign in: %s\nCode: %s\n", url, code))
}

func (r *reporter) signedIn(username string) {
	r.send(command.Event{Kind: command.SignedIn}, "Signed in as "+username+"\n")
}

func (r *reporter) formats(labels []string) {
	var text strings.Builder
	text.WriteString("Available audio formats:\n")
	for i, label := range labels {
		fmt.Fprintf(&text, "  %d) %s\n", i+1, label)
	}
	r.send(command.Event{Kind: command.ChooseFormat, Choices: labels}, text.String())
}

func (r *reporter) audio(id []byte, format string, bitrate int64) {
	if r.structured {
		r.printf("Audio  %s, %d bit/s", format, bitrate)
		return
	}
	r.printf("Audio file %x (%s, %d bit/s)\n", id, format, bitrate)
}

func (r *reporter) progress(stream string, percent int) {
	r.send(command.Event{Kind: command.Progress, Stream: stream, Percent: percent}, fmt.Sprintf("\r  %s %d%%", stream, percent))
}

func (r *reporter) audioSaved(path, fallback string) {
	if fallback == "" {
		r.saved(command.AudioSaved, path)
		return
	}
	text := "Automatically switched to " + fallback + " and saved the file."
	r.send(command.Event{Kind: command.AudioSaved, Path: path, Text: text}, text+"\nAudio completed: "+path+"\n")
}

func (r *reporter) saved(kind command.Kind, path string) {
	label := "Audio"
	if kind == command.VideoSaved {
		label = "Video"
	}
	r.send(command.Event{Kind: kind, Path: path}, label+" completed: "+path+"\n")
}

func (r *reporter) summary(succeeded, failed, notStarted int) {
	text := fmt.Sprintf("Downloads completed: %d succeeded, %d failed", succeeded, failed)
	if notStarted > 0 {
		text += fmt.Sprintf(", %d not started", notStarted)
	}
	r.send(command.Event{Kind: command.Summary, Succeeded: succeeded, Failed: failed, NotStarted: notStarted}, text+"\n")
}
