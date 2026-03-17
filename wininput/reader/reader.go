package reader

import "perry-go/wininput"

// Reader exposes raw input events via a channel.
type Reader struct {
	events <-chan wininput.KeyboardEvent
}

// Events returns the channel used to receive keyboard events.
func (r *Reader) Events() <-chan wininput.KeyboardEvent {
	if r == nil {
		return nil
	}
	return r.events
}
