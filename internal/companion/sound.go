package companion

import "fmt"

type SoundPlayer interface {
	Play(path string) error
}

type SoundNotifier struct {
	player SoundPlayer
	sounds map[EventLevel]string
}

func NewSoundNotifier(player SoundPlayer, sounds map[EventLevel]string) *SoundNotifier {
	return &SoundNotifier{
		player: player,
		sounds: sounds,
	}
}

func (n *SoundNotifier) Notify(notification Notification) error {
	path, ok := n.sounds[notification.Level]
	if !ok {
		return fmt.Errorf("no sound configured for notification level %q", notification.Level)
	}

	if path == "" {
		return fmt.Errorf("sound path for notification level %q is empty", notification.Level)
	}

	return n.player.Play(path)
}
