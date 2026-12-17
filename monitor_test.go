package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestIncidentTransitions(t *testing.T) {
	var s incident
	day := time.Date(2026, 1, 1, 23, 59, 0, 0, time.Local)
	var deliveries []bool
	deliver := func(recovery bool) bool { deliveries = append(deliveries, recovery); return true }
	fail := func(bool) bool { return false }
	s.observe(day, 80, 90, fail)
	if s.open || s.sent != 0 {
		t.Fatal("failed send opened incident")
	}
	for _, n := range []float64{79, 80, 97, 99} {
		s.observe(day, 80, n, deliver)
	}
	s.observe(day, 80, 70, fail)
	if !s.open {
		t.Fatal("failed recovery closed incident")
	}
	for _, n := range []float64{70, 70, 95} {
		s.observe(day, 80, n, deliver)
	}
	if !slices.Equal(deliveries, []bool{false, true, false}) || s.sent != 2 {
		t.Fatal(deliveries, s)
	}
	s.sent = maxNotificationsPerDay
	s.observe(day, 80, 70, deliver)
	s.observe(day, 80, 90, deliver)
	if s.open || len(deliveries) != 4 {
		t.Fatal("unexpected quota behavior", deliveries)
	}
	s.observe(day.Add(time.Minute), 80, 90, deliver)
	if !s.open || s.sent != 1 {
		t.Fatal("midnight rollover", s)
	}
	s.observe(day.AddDate(0, 0, 2), 80, 90, deliver)
	if len(deliveries) != 5 {
		t.Fatal("duplicate across midnight")
	}
}

func TestSlackDelivery(t *testing.T) {
	for _, tc := range []struct {
		name  string
		codes []int
		ok    bool
	}{
		{"transient", []int{500, 429, 200}, true}, {"permanent", []int{403}, false}, {"exhausted", []int{503, 503, 503}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]string
				if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&body) != nil || body["text"] != "alert" {
					t.Error("invalid Slack payload")
				}
				i := int(calls.Add(1)) - 1
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(tc.codes[min(i, len(tc.codes)-1)])
			}))
			defer srv.Close()
			err := sendSlack(t.Context(), slackClient, srv.URL+"/secret", "alert", time.Millisecond)
			if (err == nil) != tc.ok || int(calls.Load()) != len(tc.codes) {
				t.Fatal(err, calls.Load())
			}
		})
	}
}

func TestSlackCancellationAndRedaction(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(429)
	}))
	err := sendSlack(ctx, slackClient, srv.URL, "alert", time.Millisecond)
	srv.Close()
	if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
	err = sendSlack(t.Context(), slackClient, srv.URL+"/secret", "alert", time.Millisecond)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal(err)
	}
}

func TestMonitorWebhookSequence(t *testing.T) {
	m := NewMonitor(NewConfig())
	m.SetLogger(log.New(io.Discard, "", 0))
	messages := make(chan string, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		messages <- body["text"]
	}))
	defer srv.Close()
	values := []float64{90, 92, 70, 65}
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.watch("test-host", metric{"CPU", srv.URL, 85, 5 * time.Millisecond, func() (float64, error) {
			if len(values) == 0 {
				m.cancel()
				return 0, context.Canceled
			}
			v := values[0]
			values = values[1:]
			return v, nil
		}})
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		m.cancel()
		t.Fatal("worker stalled")
	}
	if len(messages) != 2 || !strings.Contains(<-messages, "CPU usage alert") || !strings.Contains(<-messages, "CPU usage recovered") {
		t.Fatal("expected one alert and one recovery")
	}
}

func TestBlockedWebhookDoesNotStopOtherMetrics(t *testing.T) {
	m := NewMonitor(NewConfig())
	m.SetLogger(log.New(io.Discard, "", 0))
	started := make(chan struct{})
	delivered := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if r.URL.Path == "/slow" {
			close(started)
			<-r.Context().Done()
			return
		}
		delivered <- struct{}{}
	}))
	defer srv.Close()
	defer m.cancel()
	read := func() (float64, error) { return 95, nil }
	var wg sync.WaitGroup
	wg.Go(func() { m.watch("test-host", metric{"CPU", srv.URL + "/slow", 90, time.Minute, read}) })
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("CPU delivery did not start")
	}
	wg.Go(func() { m.watch("test-host", metric{"Memory", srv.URL + "/fast", 90, time.Minute, read}) })
	select {
	case <-delivered:
	case <-time.After(3 * time.Second):
		t.Fatal("memory alert blocked")
	}
	m.cancel()
	wg.Wait()
}
