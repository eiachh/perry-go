//go:build !windows

package reader

import "errors"

// ErrUnsupported indicates raw input is unavailable on this platform.
var ErrUnsupported = errors.New("wininput reader: raw input only supported on windows")

// New returns ErrUnsupported on non-Windows platforms.
func New() (*Reader, error) {
	return nil, ErrUnsupported
}

// Stop returns ErrUnsupported on non-Windows platforms.
func (r *Reader) Stop() error {
	return ErrUnsupported
}
