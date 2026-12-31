// Package tui provides the interactive terminal interface for SpotiRip.
package tui

import (
	"context"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

// Run opens the UI on the current terminal. Jobs run the same executable
// with explicit CLI arguments. An empty path selects the offline demo.
func Run(executable, version string) error {
	a := newApp(executable)
	a.version = version
	a.loadStartup()
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err = s.Init(); err != nil {
		return err
	}
	defer s.Fini()
	s.EnablePaste()
	s.EnableMouse(tcell.MouseMotionEvents)
	a.loop(s)
	return nil
}

type app struct {
	version                       string
	compact                       bool
	activeProfile, pendingProfile string
	names                         []string
	demoProfiles                  map[string]command.Profile
	checks                        []string
	cli                           string
	opt                           options
	tab                           int
	pos                           [4]int
	reduced, quit, paste          bool
	pasted                        []rune
	dialog                        string
	link, edit                    editor
	setup, more, typing           bool
	menuIndex                     int
	pointer                       pointer
	readClipboard                 func() (string, error)
	notice                        string
	next                          task
	scroll, scrollMax             int
	job                           job
	pending                       chan event
	cancel                        context.CancelFunc
	reply                         chan int
}

func newApp(cli string) *app {
	return &app{cli: cli, opt: defaults(), pending: make(chan event, 128), readClipboard: clipboardText}
}

func (a *app) loop(s tcell.Screen) {
	keys := make(chan tcell.Event, 32)
	stop := make(chan struct{})
	defer close(stop)
	go s.ChannelEvents(keys, stop)
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	defer func() {
		if a.cancel != nil {
			a.cancel()
		}
	}()
	a.draw(s)
	for !a.quit {
		select {
		case ev, ok := <-keys:
			if !ok {
				return
			}
			switch e := ev.(type) {
			case *tcell.EventResize:
				a.pointer = pointer{}
				s.Sync()
			case *tcell.EventMouse:
				if !a.mouse(e) {
					continue
				}
			case *tcell.EventKey:
				w, h := s.Size()
				if w >= 56 && h >= 18 {
					a.key(e)
				} else if !a.paste {
					if !a.job.running && (e.Rune() == 'q' || e.Key() == tcell.KeyCtrlC) {
						a.quit = true
					}
					if a.job.running && (e.Key() == tcell.KeyCtrlC || a.dialog == "stop" && (e.Key() == tcell.KeyEnter || e.Key() == tcell.KeyEsc)) {
						a.key(e)
					}
				}
			case *tcell.EventPaste:
				a.bracket(e.Start())
			case *tcell.EventError:
				return
			}
		case msg := <-a.pending:
			a.receive(msg)
		case <-tick.C:
			if !a.job.running || a.job.picking || a.reduced && a.cli != "" {
				continue
			}
			a.advance()
		}
		if !a.quit && !a.paste {
			a.draw(s)
		}
	}
}
