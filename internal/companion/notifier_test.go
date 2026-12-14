package companion

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestConsoleNotifierNotify(t *testing.T) {
	timestamp := time.Date(2026, time.December, 11, 13, 14, 15, 0, time.UTC)
	var output bytes.Buffer
	notifier := NewConsoleNotifier(&output)

	err := notifier.Notify(Notification{
		Timestamp: timestamp,
		Level:     LevelWarning,
		Title:     "Container restarted",
		Message:   "web restarted",
	})
	if err != nil {
		t.Fatalf("Notify() error = %v, want nil", err)
	}

	want := "[13:14:15] [WARNING] Container restarted: web restarted\n"
	if got := output.String(); got != want {
		t.Errorf("Notify() output = %q, want %q", got, want)
	}
}

func TestConsoleNotifierReturnsWriterError(t *testing.T) {
	wantErr := errors.New("write failed")
	notifier := NewConsoleNotifier(errorWriter{err: wantErr})

	err := notifier.Notify(Notification{Title: "Container started"})
	if !errors.Is(err, wantErr) {
		t.Errorf("Notify() error = %v, want %v", err, wantErr)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
