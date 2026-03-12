package device

import (
	"log/slog"
	"sync"
	"time"

	"github.com/edgeagent/gateway/internal/domain"
)

// HealthTracker monitors device health via periodic checks.
type HealthTracker struct {
	registry    *Registry
	interval    time.Duration
	timeout     time.Duration
	stopCh      chan struct{}
	stoppedOnce sync.Once
}

// NewHealthTracker creates a tracker that marks devices as degraded/offline
// based on their LastSeen timestamp.
func NewHealthTracker(registry *Registry, interval, timeout time.Duration) *HealthTracker {
	return &HealthTracker{
		registry: registry,
		interval: interval,
		timeout:  timeout,
		stopCh:   make(chan struct{}),
	}
}

// Start begins periodic health checking.
func (ht *HealthTracker) Start() {
	go func() {
		ticker := time.NewTicker(ht.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ht.check()
			case <-ht.stopCh:
				return
			}
		}
	}()
	slog.Info("health tracker started", "interval", ht.interval, "timeout", ht.timeout)
}

// Stop halts the health tracker.
func (ht *HealthTracker) Stop() {
	ht.stoppedOnce.Do(func() {
		close(ht.stopCh)
		slog.Info("health tracker stopped")
	})
}

func (ht *HealthTracker) check() {
	now := time.Now()
	devices := ht.registry.List("", "")

	for _, dev := range devices {
		if dev.Status == domain.StatusOffline {
			continue
		}

		sinceLastSeen := now.Sub(dev.LastSeen)

		if sinceLastSeen > ht.timeout && dev.Status != domain.StatusOffline {
			if err := ht.registry.UpdateStatus(dev.ID, domain.StatusOffline); err != nil {
				slog.Error("failed to mark device offline", "id", dev.ID, "error", err)
			}
		} else if sinceLastSeen > ht.timeout/2 && dev.Status == domain.StatusOnline {
			if err := ht.registry.UpdateStatus(dev.ID, domain.StatusDegraded); err != nil {
				slog.Error("failed to mark device degraded", "id", dev.ID, "error", err)
			}
		}
	}
}
