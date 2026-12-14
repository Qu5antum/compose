package companion

import "errors"

type MultiNotifier struct {
	notifiers []Notifier
}

func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{
		notifiers: notifiers,
	}
}

func (n *MultiNotifier) Notify(notification Notification) error {
	var errs []error

	for _, notifier := range n.notifiers {
		if err := notifier.Notify(notification); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
