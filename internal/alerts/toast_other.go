//go:build !windows

package alerts

import (
	"context"
	"errors"
)

// Notifier dispatches a desktop notification with a title and body.
type Notifier interface {
	Notify(ctx context.Context, title, body string) error
}

// NotifierFunc adapts a function to Notifier.
type NotifierFunc func(ctx context.Context, title, body string) error

// Notify invokes the wrapped function.
func (f NotifierFunc) Notify(ctx context.Context, title, body string) error {
	return f(ctx, title, body)
}

// SendToast reports that Windows Toast notifications require Windows.
func SendToast(context.Context, string, string) error {
	return errors.New("desktop toast notifications require Windows")
}
