package compose

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// systemSoundPlayer plays WAV files using the platform's standard audio command.
type systemSoundPlayer struct{}

// Play runs the available system audio player for the current operating system.
func (systemSoundPlayer) Play(path string) error {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve sound path %q: %w", path, err)
	}

	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// PowerShell's SoundPlayer supports WAV files without an extra dependency.
		quotedPath := strings.ReplaceAll(absolutePath, "'", "''")
		script := "$player = New-Object System.Media.SoundPlayer '" + quotedPath + "'; $player.PlaySync()"
		command = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	case "darwin":
		command = exec.Command("afplay", absolutePath)
	case "linux":
		for _, player := range []string{"paplay", "aplay"} {
			if executable, lookErr := exec.LookPath(player); lookErr == nil {
				command = exec.Command(executable, absolutePath)
				break
			}
		}
		if command == nil {
			return fmt.Errorf("play sound: neither paplay nor aplay is available")
		}
	default:
		return fmt.Errorf("sound playback is not supported on %s", runtime.GOOS)
	}

	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("play sound %q: %w: %s", absolutePath, err, strings.TrimSpace(string(output)))
	}
	return nil
}
