package command

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLosslessGuideMatchesApp(t *testing.T) {
	data, err := os.ReadFile("../../docs/LOSSLESS.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(data)
	if !strings.Contains(guide, fmt.Sprintf("%d countries and territories", len(limitedLosslessMarkets))) {
		t.Error("update the country count in docs/LOSSLESS.md")
	}
	var entries []string
	for line := range strings.Lines(guide) {
		if strings.HasPrefix(line, "| **") {
			_, cell, _ := strings.Cut(line, "** | ")
			entries = append(entries, strings.Split(strings.Trim(cell, " |\r\n"), " · ")...)
		}
	}
	if len(entries) != len(limitedLosslessMarkets) {
		t.Fatalf("docs/LOSSLESS.md has %d entries, want %d", len(entries), len(limitedLosslessMarkets))
	}
	for _, code := range limitedLosslessMarkets {
		entry := countryNames[code] + " (" + code + ")"
		if !slices.Contains(entries, entry) {
			t.Errorf("missing %q in docs/LOSSLESS.md", entry)
		}
	}
}

func TestLosslessRegionList(t *testing.T) {
	last := ""
	for _, code := range limitedLosslessMarkets {
		if AccountMarket(code) != code || code <= last {
			t.Fatalf("expected sorted, unique alpha-2 codes, found %q after %q", code, last)
		}
		hint := LosslessRegionWarning(code)
		if !strings.Contains(hint, "unavailable in "+countryNames[code]) {
			t.Errorf("missing listed country name for %s", code)
		}
		last = code
	}
	for code, name := range map[string]string{"AG": "Antigua and Barbuda", "BR": "Brazil", "EG": "Egypt", "MX": "Mexico", "ZW": "Zimbabwe"} {
		if !strings.Contains(LosslessRegionWarning(code), "unavailable in "+name) {
			t.Errorf("missing region %s", name)
		}
	}
	for _, code := range []string{"DE", "US", "GB"} {
		if hint := LosslessRegionWarning(code); !strings.Contains(hint, countryNames[code]) || strings.Contains(hint, "unavailable") {
			t.Errorf("unexpected restriction for %q", code)
		}
	}
	for _, code := range []string{"", "A", "ZZ", "BRA", "B R", "ıQ"} {
		if AccountMarket(code) != "" || LosslessRegionWarning(code) != "" {
			t.Errorf("unexpected country for %q", code)
		}
	}
}
