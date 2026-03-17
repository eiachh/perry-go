package wininput

// DefaultEventBuffer is the default channel buffer size for readers/senders.
const DefaultEventBuffer = 64

// KeyboardEvent holds raw input data and parsed keyboard fields.
type KeyboardEvent struct {
	RawData    []byte
	Scancode   uint16
	VirtualKey uint16
	Key        Key
	KeyDown    bool
	Extended   bool
	Device     uintptr
}

// KeyInputEvent represents a key event to be sent via SendInput.
type KeyInputEvent struct {
	Key      Key
	KeyDown  bool
	Extended bool
}

// NewKeyInputEvent creates a new KeyInputEvent with the specified key, direction, and extended flag.
func NewKeyInputEvent(key Key, keyDown, extended bool) KeyInputEvent {
	return KeyInputEvent{
		Key:      key,
		KeyDown:  keyDown,
		Extended: extended,
	}
}

