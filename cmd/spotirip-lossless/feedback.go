package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

var errEpisodeQuality = errors.New(command.EpisodeHint)
var errQuality = errors.New("requested audio quality unavailable")

func (r *reporter) warning(message string) {
	r.send(command.Event{Kind: command.Warning, Text: message}, "Warning: "+message+"\n")
}

func (o cliOptions) wantsLossless() bool {
	return !o.SelfTest && !o.VideoOnly && (o.AudioQuality == "best" || o.AudioQuality == "flac")
}

// The account country arrives asynchronously. Never warn just because
// a country is listed. If it arrives late, update the earlier explanation.
func (r *reporter) setMarket(s string) {
	code := command.AccountMarket(s)
	if code == "" {
		return
	}
	r.marketMu.Lock()
	defer r.marketMu.Unlock()
	if r.market != "" {
		return
	}
	r.market = code
	if r.missingFLAC {
		if hint := command.LosslessRegionWarning(code); hint != "" {
			r.warning(hint)
		}
	}
}

func (r *reporter) noLossless(reason string) {
	r.marketMu.Lock()
	defer r.marketMu.Unlock()
	if r.missingFLAC {
		return
	}
	r.missingFLAC = true
	hint := command.LosslessRegionWarning(r.market)
	if hint == "" {
		hint = command.LosslessHint
	}
	r.warning(reason + " " + hint)
}

func (r *reporter) losslessRegionListed() bool {
	r.marketMu.Lock()
	defer r.marketMu.Unlock()
	return command.LosslessLimitedMarket(r.market)
}

func (r *reporter) batch(c command.Counts) {
	if !r.structured && c.Remaining() != 0 && c.Completed+c.Failed > 0 && (c.Completed+c.Failed)%max(1, c.Total/100) != 0 {
		return
	}
	r.send(command.Event{Kind: command.Batch, Counts: &c}, fmt.Sprintf("%d/%d checked (%d%%) · %d completed · %d existing · %d failed · %d remaining\n", c.Total-c.Remaining(), c.Total, c.Percent(), c.Completed, c.Existing, c.Failed, c.Remaining()))
}

func problemText(err error) string {
	var network net.Error
	switch {
	case errors.Is(err, errTryLater):
		return "Spotify still limits or declines this account. Please try again in 30 minutes. Completed files are kept."
	case errors.Is(err, errRateLimited):
		return command.RateHint
	case errors.Is(err, errEpisodeQuality):
		return command.EpisodeHint
	case errors.Is(err, errRequestedFormatRefused):
		return "Spotify declined this quality. Check your plan, region and available formats."
	case errors.Is(err, errAllFormatsRefused):
		return "Spotify declined all available formats. Check your account and track availability."
	case errors.Is(err, errSource):
		return "Check the Spotify link, URI or list file. No supported items were found."
	case errors.Is(err, errQuality):
		return "Spotify did not offer the requested quality. Choose Best available or check the format options."
	case errors.Is(err, context.Canceled):
		return "The job was stopped. Completed files are kept."
	case errors.Is(err, os.ErrPermission):
		return "Access denied. Check permissions for your files and save folder."
	case errors.Is(err, os.ErrNotExist):
		return "A required file or folder is missing. Check the paths in Files and System."
	case errors.As(err, &network):
		return "Could not reach the service. Check your connection and try again later."
	case errors.Is(err, errLogin):
		return "Spotify sign-in failed. Check your login file and account, then try again."
	default:
		return "The job could not finish. Check the source and settings. Completed files are kept."
	}
}

func (r *reporter) problem(err error, details bool) {
	message := problemText(err)
	detail := redactDebugText(err.Error())
	plain := "Error: " + message + "\n"
	if details {
		plain += detail + "\n"
	} else {
		plain += "Use --details for technical information.\n"
	}
	r.send(command.Event{Kind: command.Failure, Text: message, Detail: detail}, plain)
}
