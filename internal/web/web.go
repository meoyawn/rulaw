// Package web downloads pages from state sites, which often drop requests.
package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client repeats failed requests. HTTP must be set by the caller.
type Client struct {
	HTTP       *http.Client
	RetryDelay time.Duration // before the second attempt; doubles afterwards
	Slow       bool          // pages take long to prepare, so no attempt is short
}

// patience is how long each attempt waits for the first byte. The portal of
// acts silently drops up to half of requests and answers the rest at once.
var patience = []time.Duration{2 * time.Second, 3 * time.Second, 4 * time.Second, 6 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute, time.Minute}

const slowPage = 30 * time.Second

const longestDelay = 10 * time.Second

// ErrNoContent is the reply of a search that has found nothing.
var ErrNoContent = errors.New("HTTP 204, no content")

// Get returns the body of a page. A reply that valid refuses counts as a failure.
func (c *Client) Get(ctx context.Context, address string, valid func([]byte) error) ([]byte, error) {
	delay := c.RetryDelay
	var last error
	for attempt, wait := range patience {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
			delay = min(2*delay, longestDelay)
		}
		if c.Slow {
			wait = max(wait, slowPage)
		}
		body, final, err := c.once(ctx, address, wait)
		if err == nil && valid != nil {
			err = valid(body)
		}
		if err == nil {
			return body, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if last = err; final {
			break
		}
	}
	return nil, fmt.Errorf("download %s: %w", address, last)
}

func (c *Client) once(ctx context.Context, address string, wait time.Duration) (body []byte, final bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	silence := time.AfterFunc(wait, cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, true, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0") // kzn.ru and vsrf.ru refuse Go's default one
	response, err := c.HTTP.Do(request)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			err = fmt.Errorf("no answer in %s", wait)
		}
		return nil, false, err
	}
	defer func() { _ = response.Body.Close() }()
	if !silence.Stop() {
		return nil, false, fmt.Errorf("no answer in %s", wait)
	}
	if response.StatusCode == http.StatusNoContent {
		return nil, true, ErrNoContent
	}
	if code := response.StatusCode; code != http.StatusOK {
		return nil, code < 500 && code != http.StatusTooManyRequests, fmt.Errorf("HTTP %d", code)
	}
	body, err = io.ReadAll(response.Body)
	return body, false, err
}
