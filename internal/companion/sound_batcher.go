package companion

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// SoundGroup identifies lifecycle events that may share one sound notification.
type SoundGroup string

const (
	SoundGroupStartup  SoundGroup = "startup"
	SoundGroupShutdown SoundGroup = "shutdown"
	SoundGroupError    SoundGroup = "error"
)

// SoundBatcher coalesces notifications from the same sound group until the
// debounce window expires, then forwards one notification to the wrapped notifier.
type SoundBatcher struct {
	notifier Notifier
	window   time.Duration

	mu      sync.Mutex
	pending map[SoundGroup]Notification
	timers  map[SoundGroup]*time.Timer
	lastErr error
	closed  bool
}

// NewSoundBatcher creates a sound batcher with the provided debounce window.
func NewSoundBatcher(notifier Notifier, window time.Duration) *SoundBatcher {
	if notifier == nil {
		panic("sound batcher notifier must not be nil")
	}
	if window <= 0 {
		panic("sound batcher window must be positive")
	}

	return &SoundBatcher{
		notifier: notifier,
		window:   window,
		pending:  make(map[SoundGroup]Notification),
		timers:   make(map[SoundGroup]*time.Timer),
	}
}

// Notify adds a notification to its sound group. Notifications without a group
// are forwarded immediately so callers can adopt grouping incrementally.
func (b *SoundBatcher) Notify(notification Notification) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return errors.New("sound batcher is closed")
	}
	if b.lastErr != nil {
		return b.lastErr
	}
	if notification.SoundGroup == "" {
		return b.notifier.Notify(notification)
	}

	if current, ok := b.pending[notification.SoundGroup]; !ok || soundLevelRank(notification.Level) > soundLevelRank(current.Level) {
		b.pending[notification.SoundGroup] = notification
	}

	if timer, ok := b.timers[notification.SoundGroup]; ok {
		timer.Stop()
	}
	b.timers[notification.SoundGroup] = time.AfterFunc(b.window, func() {
		if err := b.flushGroup(notification.SoundGroup); err != nil {
			b.recordError(err)
		}
	})
	return nil
}

// Flush immediately forwards all pending sound groups and returns any notifier
// errors encountered while flushing them.
func (b *SoundBatcher) Flush() error {
	b.mu.Lock()
	groups := make([]SoundGroup, 0, len(b.pending))
	for group := range b.pending {
		groups = append(groups, group)
	}
	b.mu.Unlock()

	sort.Slice(groups, func(i, j int) bool { return groups[i] < groups[j] })
	var errs []error
	for _, group := range groups {
		if err := b.flushGroup(group); err != nil {
			errs = append(errs, err)
		}
	}

	b.mu.Lock()
	if b.lastErr != nil {
		errs = append(errs, b.lastErr)
	}
	b.mu.Unlock()
	return errors.Join(errs...)
}

// Close flushes pending notifications and prevents new notifications from being
// queued. It is safe to call Close more than once.
func (b *SoundBatcher) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	b.mu.Unlock()

	return b.Flush()
}

func (b *SoundBatcher) flushGroup(group SoundGroup) error {
	b.mu.Lock()
	notification, ok := b.pending[group]
	if !ok {
		b.mu.Unlock()
		return nil
	}
	delete(b.pending, group)
	if timer, exists := b.timers[group]; exists {
		timer.Stop()
		delete(b.timers, group)
	}
	b.mu.Unlock()

	return b.notifier.Notify(notification)
}

func (b *SoundBatcher) recordError(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lastErr == nil {
		b.lastErr = fmt.Errorf("flush sound batch: %w", err)
	}
}

func soundLevelRank(level EventLevel) int {
	switch level {
	case LevelError:
		return 3
	case LevelWarning:
		return 2
	case LevelInfo:
		return 1
	default:
		return 0
	}
}
