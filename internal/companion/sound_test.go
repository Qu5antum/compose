package companion

import (
	"errors"
	"testing"
)

type MockSoundPlayer struct {
	PlayedPath  string
	PlayedPaths []string
	Err         error
}

func (m *MockSoundPlayer) Play(path string) error {
	m.PlayedPath = path
	m.PlayedPaths = append(m.PlayedPaths, path)
	return m.Err
}

func TestSoundNotifierNotify(t *testing.T) {
	tests := []struct {
		name          string
		level         EventLevel
		expectedSound string
	}{
		{
			name:          "info notification",
			level:         LevelInfo,
			expectedSound: "sounds/info.wav",
		},
		{
			name:          "warning notification",
			level:         LevelWarning,
			expectedSound: "sounds/warning.wav",
		},
		{
			name:          "error notification",
			level:         LevelError,
			expectedSound: "sounds/error.wav",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := &MockSoundPlayer{}

			notifier := NewSoundNotifier(player, map[EventLevel]string{
				LevelInfo:    "sounds/info.wav",
				LevelWarning: "sounds/warning.wav",
				LevelError:   "sounds/error.wav",
			})

			err := notifier.Notify(Notification{Level: tt.level})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if player.PlayedPath != tt.expectedSound {
				t.Errorf(
					"expected sound %q, got %q",
					tt.expectedSound,
					player.PlayedPath,
				)
			}
		})
	}
}

func TestSoundNotifierUnknownLevel(t *testing.T) {
	player := &MockSoundPlayer{}
	notifier := NewSoundNotifier(player, map[EventLevel]string{})

	err := notifier.Notify(Notification{Level: "UNKNOWN"})
	if err == nil {
		t.Fatal("expected error for unknown notification level")
	}

	if player.PlayedPath != "" {
		t.Fatal("player should not be called")
	}
}

func TestSoundNotifierPlayerError(t *testing.T) {
	expectedErr := errors.New("audio playback failed")
	player := &MockSoundPlayer{Err: expectedErr}

	notifier := NewSoundNotifier(player, map[EventLevel]string{
		LevelError: "sounds/error.wav",
	})

	err := notifier.Notify(Notification{Level: LevelError})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected player error, got %v", err)
	}
}
