package sender

import "perry-go/wininput"

// Sender exposes a channel to send key input events.
type Sender struct {
	input  chan<- wininput.KeyInputEvent
	sender senderBackend
}

// senderBackend allows platform-specific senders to stop.
type senderBackend interface {
	Stop()
}

// InputChannel returns the channel used to send key input events.
func (s *Sender) InputChannel() chan<- wininput.KeyInputEvent {
	return s.input
}

// Stop closes the sender channel and waits for flush.
func (s *Sender) Stop() {
	if s == nil || s.sender == nil {
		return
	}
	s.sender.Stop()
}
