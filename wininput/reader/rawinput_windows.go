//go:build windows

package reader

import (
	"errors"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"perry-go/wininput"
)

const (
	wmInput    = 0x00FF
	wmDestroy  = 0x0002
	wmClose    = 0x0010
	ridInput   = 0x10000003
	ridevInput = 0x00000100

	hidUsagePageGeneric = 0x01
	hidUsageGenericKeyb = 0x06

	rawInputTypeKeyboard = 1
	riKeyBreak           = 0x0001
	riKeyE0              = 0x0002
)

type rawReader struct {
	events chan wininput.KeyboardEvent
	done   chan struct{}

	hwnd uintptr

	startOnce sync.Once
	stopOnce  sync.Once
}

// New creates a Reader that captures raw keyboard input in the background.
func New() (*Reader, error) {
	r := &rawReader{
		events: make(chan wininput.KeyboardEvent, wininput.DefaultEventBuffer),
		done:   make(chan struct{}),
	}

	if err := r.start(); err != nil {
		return nil, err
	}

	reader := &Reader{events: r.events}
	windowReaders.Store(reader, r)
	return reader, nil
}

// Stop stops the reader message loop.
func (r *Reader) Stop() error {
	if r == nil {
		return nil
	}
	return r.rawStop()
}

func (r *Reader) rawStop() error {
	if raw, ok := windowReaders.Load(r); ok {
		windowReaders.Delete(r)
		return raw.(*rawReader).Stop()
	}
	return nil
}

func (r *rawReader) start() error {
	var startErr error
	started := make(chan struct{})

	r.startOnce.Do(func() {
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			defer close(r.done)

			startErr = r.run(started)
		}()
	})

	<-started
	return startErr
}

// Stop terminates the reader message loop.
func (r *rawReader) Stop() error {
	if r.hwnd == 0 {
		return nil
	}

	stopErr := r.postClose()
	<-r.done
	return stopErr
}

func (r *rawReader) postClose() error {
	ret, _, callErr := procPostMessageW.Call(r.hwnd, wmClose, 0, 0)
	if ret == 0 {
		return callErr
	}
	return nil
}

func (r *rawReader) run(started chan struct{}) error {
	defer close(r.events)

	if err := r.registerWindowClass(); err != nil {
		close(started)
		return err
	}

	hwnd, err := r.createMessageWindow()
	if err != nil {
		close(started)
		return err
	}

	r.hwnd = hwnd
	windowReaders.Store(hwnd, r)

	if err := r.registerRawDevices(); err != nil {
		windowReaders.Delete(hwnd)
		close(started)
		return err
	}

	close(started)

	return r.messageLoop()
}

func (r *rawReader) messageLoop() error {
	var msg msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) == -1 {
			break
		}
		if ret == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	windowReaders.Delete(r.hwnd)
	return nil
}

func (r *rawReader) registerWindowClass() error {
	className, err := syscall.UTF16PtrFromString("PerryRawInputWindow")
	if err != nil {
		return err
	}

	instance, err := getModuleHandle()
	if err != nil {
		return err
	}

	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(rawWndProc),
		hInstance:     instance,
		lpszClassName: className,
	}

	ret, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if ret == 0 {
		if callErr != nil {
			return callErr
		}
		return errors.New("RegisterClassExW failed")
	}
	return nil
}

func (r *rawReader) createMessageWindow() (uintptr, error) {
	className, err := syscall.UTF16PtrFromString("PerryRawInputWindow")
	if err != nil {
		return 0, err
	}

	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
	)
	if hwnd == 0 {
		if callErr != nil {
			return 0, callErr
		}
		return 0, errors.New("CreateWindowExW failed")
	}
	return hwnd, nil
}

func (r *rawReader) registerRawDevices() error {
	devices := []rawInputDevice{
		{
			usagePage:  hidUsagePageGeneric,
			usage:      hidUsageGenericKeyb,
			dwFlags:    ridevInput,
			hwndTarget: r.hwnd,
		},
	}

	ret, _, callErr := procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&devices[0])),
		uintptr(len(devices)),
		unsafe.Sizeof(devices[0]),
	)
	if ret == 0 {
		if callErr != nil {
			return callErr
		}
		return errors.New("RegisterRawInputDevices failed")
	}
	return nil
}

func (r *rawReader) handleInput(lParam uintptr) {
	buffer, header := readRawInput(lParam)
	if buffer == nil || header.dwType != rawInputTypeKeyboard {
		return
	}

	keyboard := (*rawInput)(unsafe.Pointer(&buffer[0])).Data.Keyboard
	event := wininput.KeyboardEvent{
		RawData:    buffer,
		Scancode:   keyboard.MakeCode,
		VirtualKey: keyboard.VKey,
		Key:        wininput.VirtualKeyToKey(keyboard.VKey),
		KeyDown:    keyboard.Flags&riKeyBreak == 0,
		Extended:   keyboard.Flags&riKeyE0 != 0,
		Device:     header.hDevice,
	}

	select {
	case r.events <- event:
	default:
	}
}

func readRawInput(lParam uintptr) ([]byte, rawInputHeader) {
	var size uint32
	ret, _, _ := procGetRawInputData.Call(
		lParam,
		ridInput,
		0,
		uintptr(unsafe.Pointer(&size)),
		uintptr(unsafe.Sizeof(rawInputHeader{})),
	)
	if ret == 0xFFFFFFFF || size == 0 {
		return nil, rawInputHeader{}
	}

	buffer := make([]byte, size)
	ret, _, _ = procGetRawInputData.Call(
		lParam,
		ridInput,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&size)),
		uintptr(unsafe.Sizeof(rawInputHeader{})),
	)
	if ret == 0xFFFFFFFF {
		return nil, rawInputHeader{}
	}

	header := *(*rawInputHeader)(unsafe.Pointer(&buffer[0]))
	return buffer, header
}

func rawWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	readerValue, ok := windowReaders.Load(hwnd)
	if ok {
		reader := readerValue.(*rawReader)
		if msg == wmInput {
			reader.handleInput(lParam)
			return 0
		}
		if msg == wmClose {
			procDestroyWindow.Call(hwnd)
			return 0
		}
		if msg == wmDestroy {
			procPostQuitMessage.Call(0)
			return 0
		}
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

var (
	user32                      = syscall.NewLazyDLL("user32.dll")
	procRegisterClassExW        = user32.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32.NewProc("CreateWindowExW")
	procDefWindowProcW          = user32.NewProc("DefWindowProcW")
	procGetMessageW             = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessageW        = user32.NewProc("DispatchMessageW")
	procRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData         = user32.NewProc("GetRawInputData")
	procPostMessageW            = user32.NewProc("PostMessageW")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

var windowReaders sync.Map

type rawInputDevice struct {
	usagePage  uint16
	usage      uint16
	dwFlags    uint32
	hwndTarget uintptr
}

type rawInput struct {
	Header rawInputHeader
	Data   rawInputData
}

type rawInputData struct {
	Keyboard rawKeyboard
}

type rawKeyboard struct {
	MakeCode uint16
	Flags    uint16
	Reserved uint16
	VKey     uint16
	Message  uint32
	Extra    uint32
}

type rawInputHeader struct {
	dwType  uint32
	dwSize  uint32
	hDevice uintptr
	wParam  uintptr
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msg struct {
	hWnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type point struct {
	x int32
	y int32
}

func getModuleHandle() (uintptr, error) {
	ret, _, callErr := procGetModuleHandleW.Call(0)
	if ret == 0 {
		if callErr != nil {
			return 0, callErr
		}
		return 0, errors.New("GetModuleHandleW failed")
	}
	return ret, nil
}
