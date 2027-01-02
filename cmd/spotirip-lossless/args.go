package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

type cliOptions struct {
	command.Options
	profile, saveProfile                                        string
	preview, list, reset, details, reduced, compact, openFolder bool
	relinked                                                    bool
	debug                                                       *debugLogger
}

func parseArguments(args []string) (cliOptions, error) {
	options, err := parseFlags(args, cliOptions{Options: command.Defaults()})
	if err != nil || options.Help || options.ShowVersion {
		return options, err
	}
	if options.profile != "" {
		profile, err := command.LoadProfile(options.profile)
		if err != nil {
			return options, fmt.Errorf("cannot load profile %q: %w", options.profile, err)
		}
		// Reapply only explicit arguments, regardless of where --profile appeared.
		options, err = parseFlags(args, cliOptions{Options: profile.Options(), reduced: profile.Reduced, compact: profile.Compact})
		if err != nil {
			return options, err
		}
	}
	if options.SelfTest && options.Link == "" {
		options.Link = "https://open.spotify.com/track/5HNCy40Ni5BZJFw1TKzRsC"
	}
	if options.saveProfile != "" {
		if err := command.CheckProfileName(options.saveProfile); err != nil {
			return options, err
		}
	}
	actions := 0
	for _, enabled := range []bool{options.list, options.reset, options.preview, options.saveProfile != "", options.openFolder, options.SelfTest, options.SelfUpdate} {
		if enabled {
			actions++
		}
	}
	if actions > 1 {
		return options, fmt.Errorf("choose only one action per command")
	}
	if options.localAction() {
		if options.Link != "" && !options.preview {
			return options, fmt.Errorf("profile and folder commands do not start a job. Omit the source")
		}
		return options, options.ValidateSettings()
	}
	return options, options.Validate()
}

func parseFlags(args []string, options cliOptions) (cliOptions, error) {
	var whole, parts, manual bool
	positionalOnly := false
	for i := 0; i < len(args); i++ {
		argument := args[i]
		if positionalOnly {
			if options.Link != "" {
				return options, fmt.Errorf("only one Spotify link is allowed")
			}
			options.Link = argument
			continue
		}
		if argument == "--" {
			positionalOnly = true
			continue
		}
		var value string
		switch {
		case argument == "-h" || argument == "--help":
			options.Help = true
		case argument == "--preview":
			options.preview = true
		case argument == "--list-profiles":
			options.list = true
		case argument == "--reset-settings":
			options.reset = true
		case argument == "--open-folder":
			options.openFolder = true
		case argument == "--details":
			options.details = true
		case argument == "--compact" || argument == "--auto-layout":
			options.compact = argument == "--compact"
		case argument == "--reduce-motion" || argument == "--full-motion":
			options.reduced = argument == "--reduce-motion"
		case argument == "--profile" || argument == "--save-profile":
			if i+1 >= len(args) || args[i+1] == "" {
				return options, fmt.Errorf("%s requires a name", argument)
			}
			i++
			if argument == "--profile" {
				options.profile = args[i]
			} else {
				options.saveProfile = args[i]
			}
		case argument == "--file-name" || argument == "--folders" || argument == "--file-template" || argument == "--folder-template":
			if i+1 >= len(args) {
				return options, fmt.Errorf("%s requires a value", argument)
			}
			i++
			parts = true
			pattern, err := command.ChangePart(options.OutputTemplate, args[i], strings.HasPrefix(argument, "--folder"), strings.HasSuffix(argument, "-template"))
			if err != nil {
				return options, fmt.Errorf("%s: %w", argument, err)
			}
			options.OutputTemplate = pattern
		case argument == "--select":
			manual = true
		case argument == "--video":
			options.Video = true
		case argument == "--video-only":
			options.Video = true
			options.VideoOnly = true
		case argument == "--lyrics":
			options.Lyrics = true
		case argument == "--subtitles":
			options.Subtitles = true
		case argument == "--verify":
			options.Verify = true
		case argument == "--self-test":
			options.SelfTest = true
		case argument == "--self-update" || argument == "--update":
			options.SelfUpdate = true
		case argument == "--version":
			options.ShowVersion = true
		case argument == "--update-manifest":
			if i+1 >= len(args) {
				return options, fmt.Errorf("--update-manifest requires a URL")
			}
			i++
			options.UpdateManifest = args[i]
		case argument == "--debug-log":
			if i+1 >= len(args) {
				return options, fmt.Errorf("--debug-log requires a file path")
			}
			i++
			options.DebugLog = args[i]
		case argument == "--concurrent" || argument == "--limit" || argument == "--video-quality":
			if i+1 >= len(args) {
				return options, fmt.Errorf("%s requires a value", argument)
			}
			i++
			value = args[i]
			number, ok := command.Positive(value)
			if !ok {
				return options, fmt.Errorf("%s expects a positive integer", argument)
			}
			switch argument {
			case "--concurrent":
				options.Concurrent = number
			case "--limit":
				options.Limit = number
			case "--video-quality":
				options.VideoQuality = number
			}
		case argument == "--on-duplicate":
			if i+1 >= len(args) {
				return options, fmt.Errorf("--on-duplicate requires skip, replace, or new")
			}
			i++
			options.OnDuplicate = args[i]
		case argument == "--audio-quality":
			if i+1 >= len(args) {
				return options, fmt.Errorf("--audio-quality requires a value")
			}
			i++
			options.AudioQuality = args[i]
			options.SelectFormat = false
		case argument == "--output-template":
			if i+1 >= len(args) {
				return options, fmt.Errorf("--output-template requires a value")
			}
			i++
			whole = true
			options.OutputTemplate = args[i]
		case argument == "-o" || argument == "--output" || argument == "-credentials" || argument == "--credentials" || argument == "--wvd":
			if i+1 >= len(args) {
				return options, fmt.Errorf("%s requires a value", argument)
			}
			i++
			value = args[i]
			if argument == "-o" || argument == "--output" {
				options.OutputDir = value
			} else if argument == "--wvd" {
				options.WVDPath = value
			} else {
				options.CredentialPath = value
			}
		case strings.HasPrefix(argument, "-o="):
			options.OutputDir = strings.TrimPrefix(argument, "-o=")
		case strings.HasPrefix(argument, "--output="):
			options.OutputDir = strings.TrimPrefix(argument, "--output=")
		case strings.HasPrefix(argument, "-credentials="):
			options.CredentialPath = strings.TrimPrefix(argument, "-credentials=")
		case strings.HasPrefix(argument, "--credentials="):
			options.CredentialPath = strings.TrimPrefix(argument, "--credentials=")
		case strings.HasPrefix(argument, "--wvd="):
			options.WVDPath = strings.TrimPrefix(argument, "--wvd=")
		case strings.HasPrefix(argument, "--update-manifest="):
			options.UpdateManifest = strings.TrimPrefix(argument, "--update-manifest=")
		case strings.HasPrefix(argument, "--debug-log="):
			options.DebugLog = strings.TrimPrefix(argument, "--debug-log=")
		case strings.HasPrefix(argument, "-"):
			return options, fmt.Errorf("unknown argument: %s", argument)
		default:
			if options.Link != "" {
				return options, fmt.Errorf("only one Spotify link is allowed")
			}
			options.Link = argument
		}
	}
	if manual {
		options.SelectFormat = true
	}
	if whole && parts {
		return options, fmt.Errorf("use --output-template or separate file name and folder options")
	}
	return options, nil
}

func printUsage(writer io.Writer) {
	fmt.Fprintln(writer, "Usage: spotirip-lossless                     Open the terminal interface")
	fmt.Fprintln(writer, "       spotirip-lossless [options] <Spotify link, URI or list file>")
	fmt.Fprintln(writer, "  -h, --help     Show command-line help")
	fmt.Fprintln(writer, "  --tui          Open the interface in this terminal")
	fmt.Fprintln(writer, "  --demo         Try the interface offline using sample data")
	fmt.Fprintln(writer, "  --select       Interactively select the audio format")
	fmt.Fprintln(writer, "  --video        Also download the available music video or episode video")
	fmt.Fprintln(writer, "  --video-only   Download only the music video or episode video")
	fmt.Fprintln(writer, "  --wvd          Widevine device file for DRM-protected videos")
	fmt.Fprintln(writer, "  -o, --output   Output directory")
	fmt.Fprintln(writer, "  --credentials  Credential file path")
	fmt.Fprintln(writer, "  --concurrent   1-3 concurrent downloads (default: 2)")
	fmt.Fprintln(writer, "  --limit        Maximum number of tracks")
	fmt.Fprintln(writer, "  --on-duplicate skip, replace, or new (default: skip)")
	fmt.Fprintln(writer, "  --audio-quality best, flac, ogg320, ogg160, or aac")
	fmt.Fprintln(writer, "                  For music, best and flac prefer FLAC and allow a lower quality if unavailable.")
	for i, q := range command.AudioQualities {
		fmt.Fprintf(writer, "                 %-7s %s\n", q, command.QualityHints[i])
	}
	fmt.Fprintln(writer, "  --video-quality Maximum height in pixels")
	fmt.Fprintln(writer, "  --file-name    track-title (default), title, artist-title or title-artist")
	fmt.Fprintln(writer, "  --folders      artist-album (default), artist, album or none")
	fmt.Fprintln(writer, "  --file-template, --folder-template   Custom name or folder pattern")
	fmt.Fprintln(writer, "  --output-template {artist}/{album}/{track} - {title}.{ext}")
	fmt.Fprintln(writer, "  --preview      Show example paths and checks offline, without a link")
	fmt.Fprintln(writer, "  --open-folder  Open the existing output folder, without a link")
	fmt.Fprintln(writer, "  --profile NAME Use saved preferences. Explicit options take priority")
	fmt.Fprintln(writer, "  --save-profile NAME  Save preferences only. Use default for TUI startup")
	fmt.Fprintln(writer, "  --list-profiles      List saved profiles")
	fmt.Fprintln(writer, "  --reset-settings     Reset TUI defaults and keep named profiles")
	fmt.Fprintln(writer, "  --compact, --auto-layout, --reduce-motion, --full-motion  TUI preferences")
	fmt.Fprintln(writer, "  --details      Print technical error details")
	fmt.Fprintln(writer, "  Example        spotirip-lossless --file-name title --folders none --preview")
	fmt.Fprintln(writer, "  --lyrics       Download lyrics from Spotify")
	fmt.Fprintln(writer, "  --subtitles    Download and embed available video subtitles")
	fmt.Fprintln(writer, "  --verify       Fully decode downloaded files for verification")
	fmt.Fprintln(writer, "  --debug-log FILE  Write sanitized HTTP diagnostics to FILE")
	fmt.Fprintln(writer, "  --self-test    Verify login, metadata, PlayPlay, and cipher")
	fmt.Fprintln(writer, "  --self-update  Update the program from an update manifest")
	fmt.Fprintln(writer, "  --update-manifest URL  Update manifest URL")
	fmt.Fprintln(writer, "  --version      Show the program version")
}
