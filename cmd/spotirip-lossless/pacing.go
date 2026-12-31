package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

func randomJitter(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return time.Duration(n.Int64())
}

func jitterAround(base, spread time.Duration) time.Duration {
	if spread <= 0 {
		return base
	}
	return base - spread + randomJitter(spread*2)
}

func formatWait(d time.Duration) string {
	seconds := int(d.Round(time.Second).Seconds())
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func waitFor(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func waitForPacing(ctx context.Context, index int) error {
	if index <= 0 {
		return nil
	}
	cooldown := jitterAround(15*time.Second, 5*time.Second)
	label := "Waiting before the next track"
	if index%7 == 0 {
		cooldown += 30*time.Second + randomJitter(90*time.Second)
		label = "Longer pause before the next track"
	}
	status.printf("%s: %s\n", label, formatWait(cooldown))
	return waitFor(ctx, cooldown)
}
