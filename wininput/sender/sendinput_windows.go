//go:build windows

package sender

import (
	"errors"
	"log"
	"sync"
	"syscall"
	"unsafe"

	"perry-go/wininput"
)

const (
	inputKeyboard        = 1
	keyeventfExtendedKey = 0x0001
	keyeventfKeyUp       = 0x0002
	keyeventfScanCode    = 0x0008
	mapvkVkToVsc         = 0
)

type keySender struct {
	input chan wininput.KeyInputEvent
	done  chan struct{}

	startOnce sync.Once
	stopOnce  sync.Once
}

// New creates a Sender that forwards input events to SendInput.
func New() *Sender {
	ensureInputSize()

	s := &keySender{
		input: make(chan wininput.KeyInputEvent, wininput.DefaultEventBuffer),
		done:  make(chan struct{}),
	}

	s.start()
	return &Sender{input: s.input, sender: s}
}

func (s *keySender) start() {
	s.startOnce.Do(func() {
		go s.loop()
	})
}

// Stop closes the sender channel.
func (s *keySender) Stop() {
	s.stopOnce.Do(func() {
		close(s.input)
		<-s.done
	})
}

func (s *keySender) loop() {
	defer close(s.done)
	for event := range s.input {
		s.send(event)
	}
}

func (s *keySender) send(event wininput.KeyInputEvent) {
	vk := wininput.KeyToVirtualKey(event.Key)
	if vk == 0 {
		return
	}

	scanCodeValue, _, mapErr := procMapVirtualKeyW.Call(uintptr(vk), mapvkVkToVsc)
	scanCode := uint16(scanCodeValue)
	if scanCode == 0 {
		if mapErr != nil {
			log.Printf("wininput: MapVirtualKeyW failed: %v", mapErr)
		}
		return
	}

	input := input{
		Type: inputKeyboard,
		Ki: keyboardInput{
			VKey:     0,
			ScanCode: scanCode,
			Flags:    keyeventfScanCode,
		},
	}

	if event.Extended {
		input.Ki.Flags |= keyeventfExtendedKey
	}

	if !event.KeyDown {
		input.Ki.Flags |= keyeventfKeyUp
	}

	ret, _, sendErr := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&input)),
		unsafe.Sizeof(input),
	)
	if ret == 0 {
		if sendErr != nil {
			log.Printf("wininput: SendInput failed: %v", sendErr)
		} else {
			log.Printf("wininput: SendInput failed with unknown error")
		}
	}
}

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	procSendInput      = user32.NewProc("SendInput")
	procMapVirtualKeyW = user32.NewProc("MapVirtualKeyW")
)

type input struct {
	Type uint32
	_    uint32
	Ki   keyboardInput
	_    [8]byte
}

type keyboardInput struct {
	VKey      uint16
	ScanCode  uint16
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

func ensureInputSize() {
	if unsafe.Sizeof(input{}) != 40 {
		panic(errors.New("wininput: INPUT struct size mismatch"))
	}
}
