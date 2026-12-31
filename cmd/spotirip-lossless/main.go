package main

import (
	"context"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func main() {
	if interactive(os.Args[1:]) {
		if err := runInteractive(os.Args[1:]); err != nil {
			status.failure("Error:", err)
			os.Exit(1)
		}
		return
	}
	status.structured = os.Getenv(command.EventsEnv) == "1"
	if status.structured {
		os.Unsetenv(command.EventsEnv)
	}
	options, err := parseArguments(os.Args[1:])
	if err != nil {
		status.failure("Error:", err)
		if !status.structured {
			printUsage(os.Stderr)
		}
		os.Exit(2)
	}
	if options.Help {
		printUsage(os.Stdout)
		return
	}
	if options.ShowVersion {
		status.version(currentVersion)
		return
	}
	if options.localAction() {
		if err := options.runLocal(); err != nil {
			status.failure("Error:", err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if options.SelfUpdate {
		if _, err := runSelfUpdate(ctx, options); err != nil {
			status.failure("Error:", err)
			os.Exit(1)
		}
		return
	}
	if !options.SelfTest {
		kind, _ := splitSpotifyLink(options.Link)
		if kind == "episode" && !options.VideoOnly && options.AudioQuality == "flac" {
			status.problem(errEpisodeQuality, options.details)
			os.Exit(1)
		}
		for _, note := range options.Checks(kind) {
			status.warning(note)
		}
	}
	if options.DebugLog != "" {
		options.debug, err = openDebugLog(options.DebugLog)
		if err != nil {
			status.failure("Error: debug log:", err)
			os.Exit(1)
		}
		status.printf("Debug log: %s\n", options.DebugLog)
		protectedPaths := []string{options.DebugLog, options.CredentialPath, options.WVDPath, options.OutputDir}
		if kind, _ := splitSpotifyLink(options.Link); kind == "" {
			protectedPaths = append(protectedPaths, options.Link)
		}
		options.debug.ProtectPaths(protectedPaths...)
		options.debug.Printf("debug_start version=%s go=%s platform=%s/%s pid=%d", currentVersion, runtime.Version(), runtime.GOOS, runtime.GOARCH, os.Getpid())
	}
	if err := run(ctx, options); err != nil {
		options.debug.Printf("command_failed error=%q", err)
		status.problem(err, options.details)
		if closeErr := options.debug.Close(); closeErr != nil {
			status.failure("Error: close debug log:", closeErr)
		}
		os.Exit(1)
	}
	options.debug.Printf("command_completed")
	if err := options.debug.Close(); err != nil {
		status.failure("Error: close debug log:", err)
		os.Exit(1)
	}
}
