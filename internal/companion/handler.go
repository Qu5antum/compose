package companion

import (
	"strconv"
	"strings"
	"time"

	"github.com/docker/compose/v5/pkg/api"
)

type EventLevel string

const (
	LevelInfo    EventLevel = "INFO"
	LevelWarning EventLevel = "WARNING"
	LevelError   EventLevel = "ERROR"
)

type Notification struct {
	Timestamp  time.Time
	Title      string
	Message    string
	Level      EventLevel
	SoundGroup SoundGroup
}

// HandleEvent filters raw Compose events and maps meaningful lifecycle changes
// to notifications. Returns false for events that do not require an alert.
func HandleEvent(event api.Event) (Notification, bool) {
	service := event.Service

	switch {
	case event.Status == "start":
		return Notification{
			Timestamp:  event.Timestamp,
			Title:      "Container started",
			Message:    service + " started successfully",
			Level:      LevelInfo,
			SoundGroup: SoundGroupStartup,
		}, true

	// Differentiate graceful exits (code 0) from unexpected crashes (non-zero).
	case event.Status == "die":
		exitCode, err := strconv.Atoi(event.Attributes["exitCode"])
		if err != nil {
			return Notification{
				Timestamp:  event.Timestamp,
				Title:      "Container stopped",
				Message:    service + " exited",
				Level:      LevelWarning,
				SoundGroup: SoundGroupShutdown,
			}, true
		}

		if exitCode == 0 {
			return Notification{
				Timestamp:  event.Timestamp,
				Title:      "Container completed",
				Message:    service + " exited successfully",
				Level:      LevelInfo,
				SoundGroup: SoundGroupShutdown,
			}, true
		}

		return Notification{
			Timestamp:  event.Timestamp,
			Title:      "Container crashed",
			Message:    service + " exited with code " + strconv.Itoa(exitCode),
			Level:      LevelError,
			SoundGroup: SoundGroupError,
		}, true

	case event.Status == "oom":
		return Notification{
			Timestamp:  event.Timestamp,
			Title:      "Out of memory",
			Message:    service + " was terminated due to an OOM event",
			Level:      LevelError,
			SoundGroup: SoundGroupError,
		}, true

	case event.Status == "restart":
		return Notification{
			Timestamp: event.Timestamp,
			Title:     "Container restarted",
			Message:   service + " restarted",
			Level:     LevelWarning,
		}, true

	// Healthcheck events arrive as "health_status: <state>".
	case strings.HasPrefix(event.Status, "health_status:"):
		status := strings.TrimSpace(
			strings.TrimPrefix(event.Status, "health_status:"),
		)

		switch status {
		case "healthy":
			return Notification{
				Timestamp: event.Timestamp,
				Title:     "Healthcheck recovered",
				Message:   service + " is healthy",
				Level:     LevelInfo,
			}, true

		case "unhealthy":
			return Notification{
				Timestamp: event.Timestamp,
				Title:     "Healthcheck failed",
				Message:   service + " is unhealthy",
				Level:     LevelError,
			}, true

		case "starting":
			return Notification{
				Timestamp: event.Timestamp,
				Title:     "Healthcheck starting",
				Message:   service + " healthcheck is starting",
				Level:     LevelInfo,
			}, true
		}
	}

	return Notification{}, false
}
