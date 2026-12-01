package herdr

import (
	"context"
	"time"
)

// NewClient builds a client that sleeps for real.
func NewClient(r Runner) *Client { return &Client{Runner: r, Sleep: realSleep} }

func realSleep(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
