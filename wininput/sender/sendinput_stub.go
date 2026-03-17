//go:build !windows

package sender

import "errors"

// ErrUnsupported indicates SendInput is unavailable on this platform.
var ErrUnsupported = errors.New("wininput sender: SendInput only supported on windows")

// New returns a stub sender.
func New() *Sender {
	return &Sender{}
}
