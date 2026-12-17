package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

var slackClient = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func sendSlack(ctx context.Context, client *http.Client, url, message string, backoff time.Duration) error {
	data, err := json.Marshal(map[string]string{"text": message})
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
		if err != nil {
			return errors.New("invalid webhook URL")
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		delay := backoff << attempt
		// Transport errors can include the entire webhook secret.
		failure := errors.New("webhook request failed")
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			code := resp.StatusCode
			if code == http.StatusOK {
				return nil
			}
			failure = fmt.Errorf("webhook returned HTTP %d", code)
			if code != http.StatusTooManyRequests && code < 500 {
				return failure
			}
			if raw := resp.Header.Get("Retry-After"); raw != "" {
				if seconds, e := strconv.ParseUint(raw, 10, 32); e == nil {
					delay = max(delay, time.Duration(seconds)*time.Second)
				} else if date, e := http.ParseTime(raw); e == nil {
					delay = max(delay, time.Until(date))
				}
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == 2 {
			return failure
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
