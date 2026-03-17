package wininput

// Key represents a keyboard key.
type Key int

const (
	KeyNone Key = iota
	KeyLButton
	KeyRButton
	KeyCancel
	KeyMButton
	KeyXButton1
	KeyXButton2
	KeyBack
	KeyTab
	KeyClear
	KeyReturn
	KeyShift
	KeyControl
	KeyMenu
	KeyPause
	KeyCapital
	KeyKana
	KeyHangul
	KeyJunja
	KeyFinal
	KeyHanja
	KeyKanji
	KeyEscape
	KeyConvert
	KeyNonConvert
	KeyAccept
	KeyModeChange
	KeySpace
	KeyPrior
	KeyNext
	KeyEnd
	KeyHome
	KeyLeft
	KeyUp
	KeyRight
	KeyDown
	KeySelect
	KeyPrint
	KeyExecute
	KeySnapshot
	KeyInsert
	KeyDelete
	KeyHelp
	Key0
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9
	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ
	KeyLWin
	KeyRWin
	KeyApps
	KeySleep
	KeyNumpad0
	KeyNumpad1
	KeyNumpad2
	KeyNumpad3
	KeyNumpad4
	KeyNumpad5
	KeyNumpad6
	KeyNumpad7
	KeyNumpad8
	KeyNumpad9
	KeyMultiply
	KeyAdd
	KeySeparator
	KeySubtract
	KeyDecimal
	KeyDivide
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyF13
	KeyF14
	KeyF15
	KeyF16
	KeyF17
	KeyF18
	KeyF19
	KeyF20
	KeyF21
	KeyF22
	KeyF23
	KeyF24
	KeyNumLock
	KeyScroll
	KeyLShift
	KeyRShift
	KeyLControl
	KeyRControl
	KeyLMenu
	KeyRMenu
	KeyBrowserBack
	KeyBrowserForward
	KeyBrowserRefresh
	KeyBrowserStop
	KeyBrowserSearch
	KeyBrowserFavorites
	KeyBrowserHome
	KeyVolumeMute
	KeyVolumeDown
	KeyVolumeUp
	KeyMediaNextTrack
	KeyMediaPrevTrack
	KeyMediaStop
	KeyMediaPlayPause
	KeyLaunchMail
	KeyLaunchMediaSelect
	KeyLaunchApp1
	KeyLaunchApp2
	KeyOem1
	KeyOemPlus
	KeyOemComma
	KeyOemMinus
	KeyOemPeriod
	KeyOem2
	KeyOem3
	KeyOem4
	KeyOem5
	KeyOem6
	KeyOem7
	KeyOem8
	KeyOem102
	KeyProcessKey
	KeyPacket
	KeyAttn
	KeyCrSel
	KeyExSel
	KeyErEof
	KeyPlay
	KeyZoom
	KeyNoName
	KeyPa1
	KeyOemClear
)

// String returns the human-readable name of the key.
func (k Key) String() string {
	if name, ok := keyNames[k]; ok {
		return name
	}
	return "Unknown"
}

var keyNames = map[Key]string{
	KeyNone:             "None",
	KeyLButton:          "LButton",
	KeyRButton:          "RButton",
	KeyCancel:           "Cancel",
	KeyMButton:          "MButton",
	KeyXButton1:         "XButton1",
	KeyXButton2:         "XButton2",
	KeyBack:             "Backspace",
	KeyTab:              "Tab",
	KeyClear:            "Clear",
	KeyReturn:           "Enter",
	KeyShift:            "Shift",
	KeyControl:          "Control",
	KeyMenu:             "Alt",
	KeyPause:            "Pause",
	KeyCapital:          "CapsLock",
	KeyKana:             "Kana",
	KeyHangul:           "Hangul",
	KeyJunja:            "Junja",
	KeyFinal:            "Final",
	KeyHanja:            "Hanja",
	KeyKanji:            "Kanji",
	KeyEscape:           "Escape",
	KeyConvert:          "Convert",
	KeyNonConvert:       "NonConvert",
	KeyAccept:           "Accept",
	KeyModeChange:       "ModeChange",
	KeySpace:            "Space",
	KeyPrior:            "PageUp",
	KeyNext:             "PageDown",
	KeyEnd:              "End",
	KeyHome:             "Home",
	KeyLeft:             "Left",
	KeyUp:               "Up",
	KeyRight:            "Right",
	KeyDown:             "Down",
	KeySelect:           "Select",
	KeyPrint:            "Print",
	KeyExecute:          "Execute",
	KeySnapshot:         "PrintScreen",
	KeyInsert:           "Insert",
	KeyDelete:           "Delete",
	KeyHelp:             "Help",
	Key0:                "0",
	Key1:                "1",
	Key2:                "2",
	Key3:                "3",
	Key4:                "4",
	Key5:                "5",
	Key6:                "6",
	Key7:                "7",
	Key8:                "8",
	Key9:                "9",
	KeyA:                "A",
	KeyB:                "B",
	KeyC:                "C",
	KeyD:                "D",
	KeyE:                "E",
	KeyF:                "F",
	KeyG:                "G",
	KeyH:                "H",
	KeyI:                "I",
	KeyJ:                "J",
	KeyK:                "K",
	KeyL:                "L",
	KeyM:                "M",
	KeyN:                "N",
	KeyO:                "O",
	KeyP:                "P",
	KeyQ:                "Q",
	KeyR:                "R",
	KeyS:                "S",
	KeyT:                "T",
	KeyU:                "U",
	KeyV:                "V",
	KeyW:                "W",
	KeyX:                "X",
	KeyY:                "Y",
	KeyZ:                "Z",
	KeyLWin:             "LWin",
	KeyRWin:             "RWin",
	KeyApps:             "Apps",
	KeySleep:            "Sleep",
	KeyNumpad0:          "Numpad0",
	KeyNumpad1:          "Numpad1",
	KeyNumpad2:          "Numpad2",
	KeyNumpad3:          "Numpad3",
	KeyNumpad4:          "Numpad4",
	KeyNumpad5:          "Numpad5",
	KeyNumpad6:          "Numpad6",
	KeyNumpad7:          "Numpad7",
	KeyNumpad8:          "Numpad8",
	KeyNumpad9:          "Numpad9",
	KeyMultiply:         "Multiply",
	KeyAdd:              "Add",
	KeySeparator:        "Separator",
	KeySubtract:         "Subtract",
	KeyDecimal:          "Decimal",
	KeyDivide:           "Divide",
	KeyF1:               "F1",
	KeyF2:               "F2",
	KeyF3:               "F3",
	KeyF4:               "F4",
	KeyF5:               "F5",
	KeyF6:               "F6",
	KeyF7:               "F7",
	KeyF8:               "F8",
	KeyF9:               "F9",
	KeyF10:              "F10",
	KeyF11:              "F11",
	KeyF12:              "F12",
	KeyF13:              "F13",
	KeyF14:              "F14",
	KeyF15:              "F15",
	KeyF16:              "F16",
	KeyF17:              "F17",
	KeyF18:              "F18",
	KeyF19:              "F19",
	KeyF20:              "F20",
	KeyF21:              "F21",
	KeyF22:              "F22",
	KeyF23:              "F23",
	KeyF24:              "F24",
	KeyNumLock:          "NumLock",
	KeyScroll:           "Scroll",
	KeyLShift:           "LShift",
	KeyRShift:           "RShift",
	KeyLControl:         "LControl",
	KeyRControl:         "RControl",
	KeyLMenu:            "LAlt",
	KeyRMenu:            "RAlt",
	KeyBrowserBack:      "BrowserBack",
	KeyBrowserForward:   "BrowserForward",
	KeyBrowserRefresh:   "BrowserRefresh",
	KeyBrowserStop:      "BrowserStop",
	KeyBrowserSearch:    "BrowserSearch",
	KeyBrowserFavorites: "BrowserFavorites",
	KeyBrowserHome:      "BrowserHome",
	KeyVolumeMute:       "VolumeMute",
	KeyVolumeDown:       "VolumeDown",
	KeyVolumeUp:         "VolumeUp",
	KeyMediaNextTrack:   "MediaNextTrack",
	KeyMediaPrevTrack:   "MediaPrevTrack",
	KeyMediaStop:        "MediaStop",
	KeyMediaPlayPause:   "MediaPlayPause",
	KeyLaunchMail:       "LaunchMail",
	KeyLaunchMediaSelect: "LaunchMediaSelect",
	KeyLaunchApp1:       "LaunchApp1",
	KeyLaunchApp2:       "LaunchApp2",
	KeyOem1:             "Oem1",
	KeyOemPlus:          "Plus",
	KeyOemComma:         "Comma",
	KeyOemMinus:         "Minus",
	KeyOemPeriod:        "Period",
	KeyOem2:             "Oem2",
	KeyOem3:             "Oem3",
	KeyOem4:             "Oem4",
	KeyOem5:             "Oem5",
	KeyOem6:             "Oem6",
	KeyOem7:             "Oem7",
	KeyOem8:             "Oem8",
	KeyOem102:           "Oem102",
	KeyProcessKey:       "ProcessKey",
	KeyPacket:           "Packet",
	KeyAttn:             "Attn",
	KeyCrSel:            "CrSel",
	KeyExSel:            "ExSel",
	KeyErEof:            "ErEof",
	KeyPlay:             "Play",
	KeyZoom:             "Zoom",
	KeyNoName:           "NoName",
	KeyPa1:              "Pa1",
	KeyOemClear:         "OemClear",
}

// vkToKey maps Windows virtual key codes to Key constants.
var vkToKey = map[uint16]Key{
	0x01: KeyLButton,
	0x02: KeyRButton,
	0x03: KeyCancel,
	0x04: KeyMButton,
	0x05: KeyXButton1,
	0x06: KeyXButton2,
	0x08: KeyBack,
	0x09: KeyTab,
	0x0C: KeyClear,
	0x0D: KeyReturn,
	0x10: KeyShift,
	0x11: KeyControl,
	0x12: KeyMenu,
	0x13: KeyPause,
	0x14: KeyCapital,
	0x15: KeyKana,
	0x17: KeyJunja,
	0x18: KeyFinal,
	0x19: KeyHanja,
	0x1B: KeyEscape,
	0x1C: KeyConvert,
	0x1D: KeyNonConvert,
	0x1E: KeyAccept,
	0x1F: KeyModeChange,
	0x20: KeySpace,
	0x21: KeyPrior,
	0x22: KeyNext,
	0x23: KeyEnd,
	0x24: KeyHome,
	0x25: KeyLeft,
	0x26: KeyUp,
	0x27: KeyRight,
	0x28: KeyDown,
	0x29: KeySelect,
	0x2A: KeyPrint,
	0x2B: KeyExecute,
	0x2C: KeySnapshot,
	0x2D: KeyInsert,
	0x2E: KeyDelete,
	0x2F: KeyHelp,
	0x30: Key0,
	0x31: Key1,
	0x32: Key2,
	0x33: Key3,
	0x34: Key4,
	0x35: Key5,
	0x36: Key6,
	0x37: Key7,
	0x38: Key8,
	0x39: Key9,
	0x41: KeyA,
	0x42: KeyB,
	0x43: KeyC,
	0x44: KeyD,
	0x45: KeyE,
	0x46: KeyF,
	0x47: KeyG,
	0x48: KeyH,
	0x49: KeyI,
	0x4A: KeyJ,
	0x4B: KeyK,
	0x4C: KeyL,
	0x4D: KeyM,
	0x4E: KeyN,
	0x4F: KeyO,
	0x50: KeyP,
	0x51: KeyQ,
	0x52: KeyR,
	0x53: KeyS,
	0x54: KeyT,
	0x55: KeyU,
	0x56: KeyV,
	0x57: KeyW,
	0x58: KeyX,
	0x59: KeyY,
	0x5A: KeyZ,
	0x5B: KeyLWin,
	0x5C: KeyRWin,
	0x5D: KeyApps,
	0x5F: KeySleep,
	0x60: KeyNumpad0,
	0x61: KeyNumpad1,
	0x62: KeyNumpad2,
	0x63: KeyNumpad3,
	0x64: KeyNumpad4,
	0x65: KeyNumpad5,
	0x66: KeyNumpad6,
	0x67: KeyNumpad7,
	0x68: KeyNumpad8,
	0x69: KeyNumpad9,
	0x6A: KeyMultiply,
	0x6B: KeyAdd,
	0x6C: KeySeparator,
	0x6D: KeySubtract,
	0x6E: KeyDecimal,
	0x6F: KeyDivide,
	0x70: KeyF1,
	0x71: KeyF2,
	0x72: KeyF3,
	0x73: KeyF4,
	0x74: KeyF5,
	0x75: KeyF6,
	0x76: KeyF7,
	0x77: KeyF8,
	0x78: KeyF9,
	0x79: KeyF10,
	0x7A: KeyF11,
	0x7B: KeyF12,
	0x7C: KeyF13,
	0x7D: KeyF14,
	0x7E: KeyF15,
	0x7F: KeyF16,
	0x80: KeyF17,
	0x81: KeyF18,
	0x82: KeyF19,
	0x83: KeyF20,
	0x84: KeyF21,
	0x85: KeyF22,
	0x86: KeyF23,
	0x87: KeyF24,
	0x90: KeyNumLock,
	0x91: KeyScroll,
	0xA0: KeyLShift,
	0xA1: KeyRShift,
	0xA2: KeyLControl,
	0xA3: KeyRControl,
	0xA4: KeyLMenu,
	0xA5: KeyRMenu,
	0xA6: KeyBrowserBack,
	0xA7: KeyBrowserForward,
	0xA8: KeyBrowserRefresh,
	0xA9: KeyBrowserStop,
	0xAA: KeyBrowserSearch,
	0xAB: KeyBrowserFavorites,
	0xAC: KeyBrowserHome,
	0xAD: KeyVolumeMute,
	0xAE: KeyVolumeDown,
	0xAF: KeyVolumeUp,
	0xB0: KeyMediaNextTrack,
	0xB1: KeyMediaPrevTrack,
	0xB2: KeyMediaStop,
	0xB3: KeyMediaPlayPause,
	0xB4: KeyLaunchMail,
	0xB5: KeyLaunchMediaSelect,
	0xB6: KeyLaunchApp1,
	0xB7: KeyLaunchApp2,
	0xBA: KeyOem1,
	0xBB: KeyOemPlus,
	0xBC: KeyOemComma,
	0xBD: KeyOemMinus,
	0xBE: KeyOemPeriod,
	0xBF: KeyOem2,
	0xC0: KeyOem3,
	0xDB: KeyOem4,
	0xDC: KeyOem5,
	0xDD: KeyOem6,
	0xDE: KeyOem7,
	0xDF: KeyOem8,
	0xE2: KeyOem102,
	0xE5: KeyProcessKey,
	0xE7: KeyPacket,
	0xF6: KeyAttn,
	0xF7: KeyCrSel,
	0xF8: KeyExSel,
	0xF9: KeyErEof,
	0xFA: KeyPlay,
	0xFB: KeyZoom,
	0xFC: KeyNoName,
	0xFD: KeyPa1,
	0xFE: KeyOemClear,
}

var keyToVK = func() map[Key]uint16 {
	mapping := make(map[Key]uint16, len(vkToKey))
	for vk, key := range vkToKey {
		mapping[key] = vk
	}
	return mapping
}()

// VirtualKeyToKey converts a Windows virtual key code to a Key constant.
func VirtualKeyToKey(vk uint16) Key {
	if key, ok := vkToKey[vk]; ok {
		return key
	}
	return KeyNone
}

// KeyToVirtualKey converts a Key constant to a Windows virtual key code.
func KeyToVirtualKey(key Key) uint16 {
	if vk, ok := keyToVK[key]; ok {
		return vk
	}
	return 0
}
