package companion

import (
	"errors"
	"testing"
	"time"
)

func TestSoundBatcherGroupsNotificationsBySoundGroup(t *testing.T) {
	tests := []struct {
		name          string
		notifications []Notification
		wantPaths     []string
	}{
		{
			name: "multiple startup events produce one sound",
			notifications: []Notification{
				{SoundGroup: SoundGroupStartup, Level: LevelInfo},
				{SoundGroup: SoundGroupStartup, Level: LevelInfo},
				{SoundGroup: SoundGroupStartup, Level: LevelInfo},
			},
			wantPaths: []string{"sounds/info.wav"},
		},
		{
			name: "multiple shutdown events produce one sound",
			notifications: []Notification{
				{SoundGroup: SoundGroupShutdown, Level: LevelInfo},
				{SoundGroup: SoundGroupShutdown, Level: LevelWarning},
			},
			wantPaths: []string{"sounds/warning.wav"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := &MockSoundPlayer{}
			notifier := NewSoundNotifier(player, testSounds())
			batcher := NewSoundBatcher(notifier, time.Second)

			for _, notification := range tt.notifications {
				if err := batcher.Notify(notification); err != nil {
					t.Fatalf("Notify() error = %v", err)
				}
			}

			if err := batcher.Flush(); err != nil {
				t.Fatalf("Flush() error = %v", err)
			}

			if got := player.PlayedPaths; !equalStrings(got, tt.wantPaths) {
				t.Errorf("played paths = %#v, want %#v", got, tt.wantPaths)
			}
		})
	}
}

func TestSoundBatcherKeepsDifferentGroupsSeparate(t *testing.T) {
	player := &MockSoundPlayer{}
	notifier := NewSoundNotifier(player, testSounds())
	batcher := NewSoundBatcher(notifier, time.Second)

	for _, notification := range []Notification{
		{SoundGroup: SoundGroupStartup, Level: LevelInfo},
		{SoundGroup: SoundGroupShutdown, Level: LevelInfo},
	} {
		if err := batcher.Notify(notification); err != nil {
			t.Fatalf("Notify() error = %v", err)
		}
	}

	if err := batcher.Flush(); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}

	want := []string{"sounds/info.wav", "sounds/info.wav"}
	if !equalStrings(player.PlayedPaths, want) {
		t.Errorf("played paths = %#v, want %#v", player.PlayedPaths, want)
	}
}

func TestSoundBatcherFlushesHighestSeverity(t *testing.T) {
	player := &MockSoundPlayer{}
	notifier := NewSoundNotifier(player, testSounds())
	batcher := NewSoundBatcher(notifier, time.Second)

	for _, notification := range []Notification{
		{SoundGroup: SoundGroupStartup, Level: LevelInfo},
		{SoundGroup: SoundGroupStartup, Level: LevelError},
		{SoundGroup: SoundGroupStartup, Level: LevelWarning},
	} {
		if err := batcher.Notify(notification); err != nil {
			t.Fatalf("Notify() error = %v", err)
		}
	}

	if err := batcher.Flush(); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}

	want := []string{"sounds/error.wav"}
	if !equalStrings(player.PlayedPaths, want) {
		t.Errorf("played paths = %#v, want %#v", player.PlayedPaths, want)
	}
}

func TestSoundBatcherCloseFlushesPendingNotifications(t *testing.T) {
	player := &MockSoundPlayer{}
	notifier := NewSoundNotifier(player, testSounds())
	batcher := NewSoundBatcher(notifier, time.Hour)

	if err := batcher.Notify(Notification{
		SoundGroup: SoundGroupStartup,
		Level:      LevelInfo,
	}); err != nil {
		t.Fatalf("Notify() error = %v", err)
	}

	if err := batcher.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	want := []string{"sounds/info.wav"}
	if !equalStrings(player.PlayedPaths, want) {
		t.Errorf("played paths = %#v, want %#v", player.PlayedPaths, want)
	}
}

func TestSoundBatcherCloseReturnsFlushError(t *testing.T) {
	wantErr := errors.New("audio playback failed")
	player := &MockSoundPlayer{Err: wantErr}
	notifier := NewSoundNotifier(player, testSounds())
	batcher := NewSoundBatcher(notifier, time.Hour)

	if err := batcher.Notify(Notification{
		SoundGroup: SoundGroupStartup,
		Level:      LevelInfo,
	}); err != nil {
		t.Fatalf("Notify() error = %v", err)
	}

	if err := batcher.Close(); !errors.Is(err, wantErr) {
		t.Fatalf("Close() error = %v, want %v", err, wantErr)
	}
}

func TestSoundBatcherCloseIsIdempotent(t *testing.T) {
	player := &MockSoundPlayer{}
	notifier := NewSoundNotifier(player, testSounds())
	batcher := NewSoundBatcher(notifier, time.Hour)

	if err := batcher.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}
	if err := batcher.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
}

func testSounds() map[EventLevel]string {
	return map[EventLevel]string{
		LevelInfo:    "sounds/info.wav",
		LevelWarning: "sounds/warning.wav",
		LevelError:   "sounds/error.wav",
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
