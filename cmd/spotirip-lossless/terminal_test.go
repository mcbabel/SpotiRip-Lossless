package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestInteractiveInvocation(t *testing.T) {
	for _, test := range []struct {
		args []string
		want bool
	}{
		{nil, true},
		{[]string{"--tui"}, true},
		{[]string{"--demo"}, true},
		{[]string{""}, false},
		{[]string{"--version"}, false},
		{[]string{"--help"}, false},
		{[]string{"--video"}, false},
		{[]string{"--demo", "--version"}, false},
		{[]string{"--", "--tui"}, false},
		{[]string{"spotify:track:0123456789abcdefghijkL"}, false},
		{[]string{"links.txt"}, false},
		{[]string{"--concurrent", "2", "--", "links.txt"}, false},
	} {
		if got := interactive(test.args); got != test.want {
			t.Errorf("interactive(%q) = %t", test.args, got)
		}
	}
}
func TestInteractiveHelp(t *testing.T) {
	var out bytes.Buffer
	printUsage(&out)
	for _, s := range []string{"terminal interface", "--tui", "--demo", "--version", "--output-template"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("usage is missing %q", s)
		}
	}
}
