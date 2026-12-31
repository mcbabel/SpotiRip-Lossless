package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

type event struct {
	command.Event
	done bool
	err  error
}
type job struct {
	counts              command.Counts
	problem, warning    string
	audioNote           string
	details             []string
	opt                 options
	task                task
	state               string
	running, picking    bool
	login, code         string
	formats, log        []string
	pick, offset, ticks int
	saved               [2]int
	last                [2]string
	stream              string
	percent             int
}

func (j *job) add(s string) {
	j.log = append(j.log, s)
	if j.offset > 0 {
		j.offset++
	}
	if len(j.log) > 250 {
		j.log = j.log[1:]
		j.offset = min(j.offset, 249)
	}
}

func (a *app) start() {
	a.tab = activity
	a.job = job{opt: a.opt, task: a.next, state: "Running", running: true}
	if a.cli == "" {
		a.job.add("Offline preview · No files will be written")
		if a.next == transfer {
			a.job.counts.Total = 1
		}
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.reply = make(chan int, 1)
	go runCLI(ctx, a.cli, a.opt.request(a.next).Args(), a.pending, a.reply)
}

func (a *app) finish(state string) {
	j := &a.job
	j.state = state
	j.running = false
	j.login = ""
	j.code = ""
	j.picking = false
	j.stream = ""
	if a.dialog == "stop" {
		a.dialog = ""
	}
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.reply = nil
}

func runCLI(ctx context.Context, path string, args []string, out chan<- event, reply <-chan int) {
	cmd := exec.CommandContext(ctx, path, args...)
	// The CLI handles sign-in through its own file. Never pass a
	// credentials variable from the TUI environment to a child.
	for _, entry := range cmd.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.EqualFold(key, "SPOTIFY_CREDENTIALS") && !strings.EqualFold(key, command.EventsEnv) {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, command.EventsEnv+"=1")
	cmd.WaitDelay = 2 * time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		out <- event{done: true, err: err}
		return
	}
	defer input.Close()
	reader, err := cmd.StdoutPipe()
	if err != nil {
		out <- event{done: true, err: err}
		return
	}
	defer reader.Close()
	if err = cmd.Start(); err != nil {
		out <- event{done: true, err: err}
		return
	}
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		for {
			select {
			case value := <-reply:
				if _, e := fmt.Fprintln(input, value); e != nil {
					return
				}
			case <-finished:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
	decoder := json.NewDecoder(reader)
	for {
		var msg command.Event
		if err = decoder.Decode(&msg); err != nil {
			break
		}
		out <- event{Event: msg}
	}
	if err != io.EOF {
		// Discard raw output. It can contain private information.
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		err = errors.New("invalid worker event")
	} else {
		err = cmd.Wait()
	}
	out <- event{done: true, err: err}
}

var secret = regexp.MustCompile("(?i)(bearer[ =]|access_token|refresh_token|client_secret|authorization:|cookie:|password|credential[s]? data)")
var queryString = regexp.MustCompile("(https?://[^ ?]+)[?][^ ]+")

func (a *app) receive(e event) {
	j := &a.job
	if e.done {
		switch {
		case j.state == "Stopping":
			a.finish("Stopped")
		case e.err != nil:
			if j.problem == "" {
				j.problem = "The worker stopped. Check the details and your settings."
				j.details = append(j.details, safeMessage(e.err.Error()))
			}
			state := "Failed"
			if j.counts.Remaining() > 0 {
				state = "Interrupted"
			} else if j.counts.Completed > 0 {
				state = "Partial success"
			}
			a.finish(state)
		default:
			a.finish("Completed")
		}
		return
	}
	if j.state == "Stopping" {
		return
	}
	var s string
	switch e.Kind {
	case command.Login:
		j.login, j.code = clean(e.URL), clean(e.Code)
		j.state = "Sign in"
		if a.dialog != "edit" && a.dialog != "choice" && a.dialog != "confirmPrefs" {
			a.tab = activity
		}
		return
	case command.SignedIn:
		j.login, j.code = "", ""
		s = "Signed in"
		j.state = "Running"
	case command.ChooseFormat:
		j.formats = make([]string, len(e.Choices))
		for i, choice := range e.Choices {
			j.formats[i] = fmt.Sprintf("%d) %s", i+1, clean(choice))
		}
		j.pick = 0
		j.picking = true
		j.state = "Pick a format"
		if a.dialog != "edit" && a.dialog != "choice" && a.dialog != "confirmPrefs" {
			a.tab = activity
		}
		return
	case command.Batch:
		if e.Counts != nil {
			j.counts = *e.Counts
		}
		return
	case command.Warning:
		j.warning = safeMessage(e.Text)
		s = "Warning  " + j.warning
	case command.Failure:
		j.problem = safeMessage(e.Text)
		for _, line := range strings.Split(e.Detail, "\n") {
			if len(j.details) >= 100 {
				j.details = append(j.details, "More errors omitted.")
				break
			}
			if line != "" {
				j.details = append(j.details, safeMessage(line))
			}
		}
		return
	case command.Progress:
		j.stream, j.percent = clean(e.Stream), min(100, max(0, e.Percent))
		return
	case command.AudioSaved, command.VideoSaved:
		i := 0
		if e.Kind == command.VideoSaved {
			i = 1
		} else {
			j.audioNote = safeMessage(e.Text)
			if j.audioNote != "" {
				j.add(j.audioNote)
			}
		}
		j.saved[i]++
		j.last[i] = filepath.Base(clean(e.Path))
		j.stream = ""
		s = []string{"Audio", "Video"}[i] + " completed: " + e.Path
	case command.Summary:
		s = fmt.Sprintf("%d succeeded, %d failed", e.Succeeded, e.Failed)
		if e.NotStarted > 0 {
			s += fmt.Sprintf(", %d not started", e.NotStarted)
		}
	case command.Version, command.Message:
		s = e.Text
	}
	if s = safeMessage(s); s != "" {
		j.add(s)
	}
}

func safeMessage(s string) string {
	s = strings.TrimSpace(clean(s))
	if secret.MatchString(s) {
		return "[Sensitive output hidden]"
	}
	return queryString.ReplaceAllString(s, "$1")
}

func (a *app) advance() {
	j := &a.job
	if j.picking {
		return
	}
	j.ticks++
	if a.cli != "" {
		return
	}
	if j.task != transfer {
		if j.ticks == 10 {
			j.add("Simulated  " + string(j.task))
			a.finish("Preview finished")
		}
		return
	}
	if j.ticks == 4 && j.opt.manual() {
		a.receive(event{Event: command.Event{Kind: command.ChooseFormat, Choices: []string{"FLAC", "OGG 320", "AAC 24"}}})
	}
	if j.ticks == 7 {
		j.add("Lea North  /  Relay  /  Low Tide")
	}
	for i, on := range []bool{j.opt.audio(), j.opt.video()} {
		if on && j.ticks == demoEnd(i) {
			ext := j.opt.extension()
			if i == 1 {
				ext = "mp4"
			}
			if i == 0 && j.opt.manual() {
				ext = []string{"flac", "ogg", "m4a"}[j.pick]
			}
			a.receive(event{Event: command.Event{Kind: []command.Kind{command.AudioSaved, command.VideoSaved}[i], Path: j.opt.filePreview(ext)}})
		}
	}
	if j.ticks == demoEnd(0)+2 && j.opt.lyrics && j.opt.audio() && sourceKind(j.opt.source) != "episode" {
		j.add("Lyrics  /  Low Tide.lrc")
	}
	if j.ticks >= demoEnd(1)+6 || !j.opt.video() && j.ticks >= demoEnd(0)+6 {
		if j.opt.verify {
			j.add("Verification simulated")
		}
		if sourceKind(j.opt.source) == "playlist" {
			j.add("Playlist  /  Relay.m3u8")
		}
		j.counts.Completed = 1
		a.finish("Preview finished")
	}
}

func demoEnd(i int) int { return []int{32, 74}[i] }

func (o options) extension() string {
	q := command.AudioQualities[o.quality]
	if o.manual() {
		q = "best"
	}
	return command.ExampleExtension(q, sourceKind(o.source))
}

func (j job) result(i int) string {
	if j.saved[i] == 0 {
		return "No new files"
	}
	return strconv.Itoa(j.saved[i]) + " saved"
}
