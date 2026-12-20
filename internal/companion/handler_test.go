package companion

import (
	"testing"
	"time"

	"github.com/docker/compose/v5/pkg/api"
)

func TestHandleEvent(t *testing.T) {
	tests := []struct {
		name         string
		event        api.Event
		want         Notification
		wantNotified bool
	}{
		{
			name:  "start",
			event: api.Event{Service: "web", Status: "start"},
			want: Notification{
				Title:      "Container started",
				Message:    "web started successfully",
				Level:      LevelInfo,
				SoundGroup: SoundGroupStartup,
			},
			wantNotified: true,
		},
		{
			name:  "die with exit code zero",
			event: api.Event{Service: "web", Status: "die", Attributes: map[string]string{"exitCode": "0"}},
			want: Notification{
				Title:      "Container completed",
				Message:    "web exited successfully",
				Level:      LevelInfo,
				SoundGroup: SoundGroupShutdown,
			},
			wantNotified: true,
		},
		{
			name:  "die with nonzero exit code",
			event: api.Event{Service: "web", Status: "die", Attributes: map[string]string{"exitCode": "1"}},
			want: Notification{
				Title:      "Container crashed",
				Message:    "web exited with code 1",
				Level:      LevelError,
				SoundGroup: SoundGroupError,
			},
			wantNotified: true,
		},
		{
			name:  "die without valid exit code",
			event: api.Event{Service: "web", Status: "die"},
			want: Notification{
				Title:      "Container stopped",
				Message:    "web exited",
				Level:      LevelWarning,
				SoundGroup: SoundGroupShutdown,
			},
			wantNotified: true,
		},
		{
			name:  "oom",
			event: api.Event{Service: "web", Status: "oom"},
			want: Notification{
				Title:      "Out of memory",
				Message:    "web was terminated due to an OOM event",
				Level:      LevelError,
				SoundGroup: SoundGroupError,
			},
			wantNotified: true,
		},
		{
			name:  "restart",
			event: api.Event{Service: "web", Status: "restart"},
			want: Notification{
				Title:   "Container restarted",
				Message: "web restarted",
				Level:   LevelWarning,
			},
			wantNotified: true,
		},
		{
			name:  "healthy",
			event: api.Event{Service: "web", Status: "health_status: healthy"},
			want: Notification{
				Title:   "Healthcheck recovered",
				Message: "web is healthy",
				Level:   LevelInfo,
			},
			wantNotified: true,
		},
		{
			name:  "unhealthy",
			event: api.Event{Service: "web", Status: "health_status: unhealthy"},
			want: Notification{
				Title:   "Healthcheck failed",
				Message: "web is unhealthy",
				Level:   LevelError,
			},
			wantNotified: true,
		},
		{
			name:  "starting healthcheck",
			event: api.Event{Service: "web", Status: "health_status: starting"},
			want: Notification{
				Title:   "Healthcheck starting",
				Message: "web healthcheck is starting",
				Level:   LevelInfo,
			},
			wantNotified: true,
		},
		{
			name:         "stop is ignored",
			event:        api.Event{Service: "web", Status: "stop"},
			wantNotified: false,
		},
		{
			name:         "unknown health status is ignored",
			event:        api.Event{Service: "web", Status: "health_status: unknown"},
			wantNotified: false,
		},
		{
			name:         "unknown event is ignored",
			event:        api.Event{Service: "web", Status: "unknown"},
			wantNotified: false,
		},
	}

	timestamp := time.Date(2026, time.December, 11, 13, 14, 15, 0, time.UTC)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.event.Timestamp = timestamp
			if tt.wantNotified {
				tt.want.Timestamp = timestamp
			}

			got, notified := HandleEvent(tt.event)

			// Compare the full notification so title, message, and severity stay consistent.
			if got != tt.want {
				t.Errorf("HandleEvent() notification = %#v, want %#v", got, tt.want)
			}
			// Ignored events must not accidentally produce alerts.
			if notified != tt.wantNotified {
				t.Errorf("HandleEvent() notified = %t, want %t", notified, tt.wantNotified)
			}
		})
	}
}
