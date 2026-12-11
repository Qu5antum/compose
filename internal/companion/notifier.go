package companion

import (
	"fmt"
	"io"
)

// Notifier delivers a prepared notification through a chosen output channel.
type Notifier interface {
	Notify(notification Notification) error
}

// ConsoleNotifier writes notifications as formatted lines to an io.Writer.
type ConsoleNotifier struct {
	output io.Writer
}

// NewConsoleNotifier creates a notifier that writes to output.
func NewConsoleNotifier(output io.Writer) *ConsoleNotifier {
	return &ConsoleNotifier{output: output}
}

// Notify formats and writes a notification, returning any writer error.
func (n *ConsoleNotifier) Notify(notification Notification) error {
	_, err := fmt.Fprintf(
		n.output,
		"[%s] [%s] %s: %s\n",
		notification.Timestamp.Format("15:04:05"),
		notification.Level,
		notification.Title,
		notification.Message,
	)
	return err
}
