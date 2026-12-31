package command

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Keep this allowlist independent from job options. A profile must never
// contain a source, session, debug log, device file or an action to run.
type Profile struct {
	Output       string `json:"output"`
	Pattern      string `json:"pattern"`
	Quality      string `json:"quality"`
	Duplicate    string `json:"duplicate"`
	Workers      int    `json:"workers"`
	SelectFormat bool   `json:"select_format"`
	Reduced      bool   `json:"reduce_motion"`
	Compact      bool   `json:"compact"`
}

func (o Options) Profile(reduced, compact bool) Profile {
	pattern := o.OutputTemplate
	if pattern == "" {
		pattern = DefaultTemplate
	}
	return Profile{Output: o.OutputDir, Pattern: pattern, Quality: o.AudioQuality, Duplicate: o.OnDuplicate, Workers: o.Concurrent, SelectFormat: o.SelectFormat, Reduced: reduced, Compact: compact}
}

func (p Profile) Options() Options {
	o := Defaults()
	o.OutputDir = p.Output
	o.OutputTemplate = p.Pattern
	o.AudioQuality = p.Quality
	o.OnDuplicate = p.Duplicate
	o.Concurrent = p.Workers
	o.SelectFormat = p.SelectFormat
	return o
}

func (p Profile) validate() error {
	if strings.TrimSpace(p.Output) == "" || p.Pattern == "" {
		return errors.New("profile needs a save folder and a file name")
	}
	for _, s := range []string{p.Output, p.Pattern} {
		if len([]rune(s)) > 4096 || strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) >= 0 {
			return errors.New("invalid characters or length in profile path")
		}
	}
	return p.Options().ValidateSettings()
}

var profileName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9 _-]{0,31}$")

func CheckProfileName(name string) error {
	if !profileName.MatchString(name) || strings.TrimSpace(name) != name || (strings.EqualFold(name, "default") && name != "default") {
		return errors.New("use 1–32 letters A–Z, digits, spaces, - or _ and start with a letter or digit. Use default for startup settings")
	}
	return nil
}

func profileDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "spotirip-lossless", "profiles"), nil
}

func profilePath(name string) (string, error) {
	if err := CheckProfileName(name); err != nil {
		return "", err
	}
	dir, err := profileDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "profile-"+name+".json"), nil
}

func ListProfiles() ([]string, error) {
	dir, err := profileDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		name := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "profile-"), ".json")
		if e.Type().IsRegular() && e.Name() == "profile-"+name+".json" && CheckProfileName(name) == nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

func LoadProfile(name string) (Profile, error) {
	var p Profile
	path, err := profilePath(name)
	if err != nil {
		return p, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return p, fmt.Errorf("cannot read profile %q, check its JSON or reset it", name)
	}
	return p, p.validate()
}

func SaveProfile(name string, p Profile) error {
	path, err := profilePath(name)
	if err != nil {
		return err
	}
	if err = p.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(data, '\n'))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func ResetSettings() error {
	path, err := profilePath("default")
	if err != nil {
		return err
	}
	if err = os.Remove(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
