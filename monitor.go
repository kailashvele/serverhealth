package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

const maxNotificationsPerDay = 5

type Monitor struct {
	config *Config
	logger *log.Logger
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

func NewMonitor(config *Config) *Monitor {
	ctx, cancel := context.WithCancel(context.Background())
	return &Monitor{config: config, logger: log.New(os.Stdout, "", log.LstdFlags), ctx: ctx, cancel: cancel, done: make(chan struct{})}
}

func (m *Monitor) SetLogger(logger *log.Logger) { m.logger = logger }

type metric struct {
	name, url string
	threshold int
	interval  time.Duration
	read      func() (float64, error)
}

func (m *Monitor) Start() {
	defer close(m.done)
	host, ip := GetServerInfo()
	server := fmt.Sprintf("%s (%s)", host, ip)
	m.logger.Printf("Monitoring server: %s", server)
	c := m.config
	interval := time.Duration(c.CheckInterval) * time.Minute
	var wg sync.WaitGroup
	start := func(check metric) {
		wg.Go(func() { m.watch(server, check) })
	}
	if c.CPUEnabled {
		start(metric{
			name: "CPU", url: c.SlackCPUMemoryWebhookURL, threshold: c.CPUThreshold,
			interval: interval,
			read:     func() (float64, error) { return GetCPUUsage(m.ctx) },
		})
	}
	if c.MemoryEnabled {
		start(metric{
			name: "Memory", url: c.SlackCPUMemoryWebhookURL, threshold: c.MemoryThreshold,
			interval: interval, read: GetMemoryUsage,
		})
	}
	if c.DiskEnabled {
		start(metric{
			name: "Disk", url: c.SlackDiskWebhookURL, threshold: c.DiskThreshold,
			interval: time.Duration(c.DiskCheckInterval) * time.Hour,
			read: func() (float64, error) {
				n, err := GetDiskUsage()
				return float64(n), err
			},
		})
	}
	wg.Wait()
	m.logger.Println("Monitoring service stopped.")
}

func (m *Monitor) Stop() {
	m.cancel()
	<-m.done
}

// Each worker owns its incident state and performs at most one delivery at a time.
func (m *Monitor) watch(server string, metric metric) {
	ticker := time.NewTicker(metric.interval)
	defer ticker.Stop()
	var state incident
	for m.ctx.Err() == nil {
		value, err := metric.read()
		if err != nil {
			if m.ctx.Err() == nil {
				m.logger.Printf("Error checking %s usage: %v", metric.name, err)
			}
		} else {
			state.observe(time.Now(), metric.threshold, value, func(recovery bool) bool {
				emoji, event := ":warning:", "alert"
				if recovery {
					emoji, event = ":white_check_mark:", "recovered"
				} else if value >= 95 {
					emoji = ":x:"
				}
				message := fmt.Sprintf("%s Server: %s\n%s usage %s: %.2f%% used (threshold %d%%).", emoji, server, metric.name, event, value, metric.threshold)
				// Leave time for the next sample even with a long Retry-After.
				ctx, cancel := context.WithTimeout(m.ctx, 45*time.Second)
				defer cancel()
				if err := sendSlack(ctx, slackClient, metric.url, message, time.Second); err != nil {
					if m.ctx.Err() == nil {
						m.logger.Printf("%s Slack delivery failed: %v", metric.name, err)
					}
					return false
				}
				m.logger.Printf("%s %s delivered", metric.name, event)
				return true
			})
		}
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Only acknowledged alerts open incidents. Recoveries never consume the alert budget.
type incident struct {
	open bool
	day  string
	sent int
}

func (s *incident) observe(now time.Time, threshold int, value float64, deliver func(bool) bool) {
	if day := now.Format(time.DateOnly); day != s.day {
		s.day = day
		s.sent = 0
	}
	high := value >= float64(threshold)
	if high == s.open || (high && s.sent >= maxNotificationsPerDay) {
		return
	}
	if deliver(!high) {
		s.open = high
		if high {
			s.sent++
		}
	}
}
