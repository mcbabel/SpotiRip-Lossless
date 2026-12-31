package tui

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

// The test binary doubles as an offline, interactive child process.
func TestFixture(t *testing.T) {
	if os.Getenv("TUI_HELPER") == "malformed" {
		os.Stdout.WriteString("invalid: sample-private-value")
		os.Exit(1)
	}
	if os.Getenv("TUI_HELPER") != "yes" {
		return
	}
	if os.Getenv(command.EventsEnv) != "1" || os.Getenv("SPOTIFY_CREDENTIALS") != "" {
		os.Exit(3)
	}
	emit := json.NewEncoder(os.Stdout).Encode
	emit(command.Event{Kind: command.Login, URL: "https://example.com/", Code: "TESTCODE"})
	emit(command.Event{Kind: command.SignedIn})
	emit(command.Event{Kind: command.ChooseFormat, Choices: []string{"FLAC", "OGG 320"}})
	s, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil || strings.TrimSpace(s) != "2" {
		os.Exit(2)
	}
	emit(command.Event{Kind: command.AudioSaved, Path: "test.ogg"})
	emit(command.Event{Kind: command.Progress, Stream: "video/mp4", Percent: 55})
	emit(command.Event{Kind: command.VideoSaved, Path: "test.mp4"})
	emit(command.Event{Kind: command.Message, Text: "Authorization: Bearer hidden"})
	os.Exit(0)
}

func TestChildPrompt(t *testing.T) {
	t.Setenv("TUI_HELPER", "yes")
	t.Setenv("SPOTIFY_CREDENTIALS", "test-only")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	a := newApp("fixture")
	a.reply = make(chan int, 1)
	a.job.running = true
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	go runCLI(ctx, exe, []string{"-test.run=^TestFixture$"}, a.pending, a.reply)
	seenCode, seenProgress, selected := false, false, false
	for a.job.running {
		select {
		case msg := <-a.pending:
			a.receive(msg)
			if a.job.picking {
				press(a, tcell.KeyDown)
				press(a, tcell.KeyEnter)
				selected = true
			}
			if a.job.code == "TESTCODE" {
				seenCode = true
			}
			if a.job.stream == "video/mp4" && a.job.percent == 55 {
				seenProgress = true
			}
		case <-ctx.Done():
			t.Fatal("interactive process did not finish")
		}
	}
	if !seenCode || !seenProgress || !selected || a.job.saved != [2]int{1, 1} || a.job.state != "Completed" || a.job.code != "" || a.job.login != "" {
		t.Fatal(a.job)
	}
	s := strings.Join(a.job.log, "\n")
	for _, v := range []string{"sample-user", "TESTCODE", "Bearer hidden", "https://example.com"} {
		if strings.Contains(s, v) {
			t.Fatal("sensitive output in activity log")
		}
	}
}

func TestCancelChild(t *testing.T) {
	t.Setenv("TUI_HELPER", "yes")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(exe)
	a.cancel = cancel
	a.job.running = true
	a.tab = activity
	go runCLI(ctx, exe, []string{"-test.run=^TestFixture$"}, a.pending, make(chan int))
	timeout := time.After(9 * time.Second)
	for a.job.running {
		select {
		case ev := <-a.pending:
			a.receive(ev)
			if a.job.picking && a.job.state != "Stopping" {
				press(a, tcell.KeyEsc)
				press(a, tcell.KeyEnter)
			}
		case <-timeout:
			t.Fatal("timed out")
		}
	}
	if a.job.state != "Stopped" {
		t.Fatal(a.job.state)
	}
}

func TestLoginDuringEdit(t *testing.T) {
	a := newApp("fixture")
	a.tab = files
	press(a, tcell.KeyEnter)
	a.receive(event{Event: command.Event{Kind: command.Login, URL: "https://example.com"}})
	press(a, tcell.KeyEnter)
	if a.opt.output != "downloads" {
		t.Error("wrong field")
	}
}

func TestLogMessagesCannotControlTheUI(t *testing.T) {
	a := newApp("test")
	a.job.running = true
	for _, text := range []string{"Audio completed: song.ogg", "Open this URL to sign in: https://example.org", "Selection [1 = highest quality]: ", "video/mp4 90%"} {
		a.receive(event{Event: command.Event{Kind: command.Message, Text: text}})
	}
	if a.job.saved != [2]int{} || a.job.picking || a.job.login != "" || a.job.stream != "" {
		t.Fatal("log text changed worker state")
	}
	a.receive(event{Event: command.Event{Kind: command.Summary, Succeeded: 4, Failed: 1, NotStarted: 2}})
	if got := a.job.log[len(a.job.log)-1]; got != "4 succeeded, 1 failed, 2 not started" {
		t.Fatal(got)
	}
}

func TestMalformedWorkerOutput(t *testing.T) {
	t.Setenv("TUI_HELPER", "malformed")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(exe)
	a.job.running = true
	runCLI(ctx, exe, []string{"-test.run=^TestFixture$"}, a.pending, nil)
	a.receive(<-a.pending)
	if a.job.state != "Failed" || strings.Contains(strings.Join(a.job.log, " "), "sample-private-value") {
		t.Fatal("malformed event was accepted or error was not redacted")
	}
}
