package tailnative

import (
	"fmt"
	"strings"
)

// Carbon modifier masks (from HIToolbox/Events.h).
const (
	hkCmdKey     uint32 = 1 << 8
	hkShiftKey   uint32 = 1 << 9
	hkOptionKey  uint32 = 1 << 11
	hkControlKey uint32 = 1 << 12
)

type globalKeyBinding struct {
	spec string
	fn   func()
}

// Carbon ANSI/function virtual key codes (verified against macOS HIToolbox/Events.h).
var globalKeyCodes = map[string]uint32{
	"a": 0x00, "s": 0x01, "d": 0x02, "f": 0x03, "h": 0x04, "g": 0x05,
	"z": 0x06, "x": 0x07, "c": 0x08, "v": 0x09, "b": 0x0B, "q": 0x0C,
	"w": 0x0D, "e": 0x0E, "r": 0x0F, "y": 0x10, "t": 0x11,
	"1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15, "6": 0x16, "5": 0x17,
	"=": 0x18, "9": 0x19, "7": 0x1A, "-": 0x1B, "8": 0x1C, "0": 0x1D,
	"]": 0x1E, "o": 0x1F, "u": 0x20, "[": 0x21, "i": 0x22, "p": 0x23,
	"l": 0x25, "j": 0x26, "'": 0x27, "k": 0x28, ";": 0x29, `\`: 0x2A,
	",": 0x2B, "/": 0x2C, "n": 0x2D, "m": 0x2E, ".": 0x2F, "`": 0x32,
	"return": 0x24, "enter": 0x24,
	"tab":       0x30,
	"space":     0x31,
	"delete":    0x33, "backspace": 0x33,
	"escape": 0x35, "esc": 0x35,
	"f1": 0x7A, "f2": 0x78, "f3": 0x63, "f4": 0x76,
	"f5": 0x60, "f6": 0x61, "f7": 0x62, "f8": 0x64,
	"f9": 0x65, "f10": 0x6D, "f11": 0x67, "f12": 0x6F,
}

func parseGlobalHotkey(spec string) (keyCode uint32, mods uint32, err error) {
	raw := strings.TrimSpace(strings.ToLower(spec))
	if raw == "" {
		return 0, 0, fmt.Errorf("empty hotkey spec")
	}
	parts := strings.Split(raw, "+")
	keyToken := ""
	for _, p := range parts {
		tok := strings.TrimSpace(p)
		if tok == "" {
			continue
		}
		switch tok {
		case "cmd", "command", "meta", "super":
			mods |= hkCmdKey
		case "shift":
			mods |= hkShiftKey
		case "opt", "option", "alt":
			mods |= hkOptionKey
		case "ctrl", "control":
			mods |= hkControlKey
		default:
			if keyToken != "" {
				return 0, 0, fmt.Errorf("multiple keys in hotkey %q", spec)
			}
			keyToken = tok
		}
	}
	if keyToken == "" {
		return 0, 0, fmt.Errorf("missing key in hotkey %q", spec)
	}
	code, ok := globalKeyCodes[keyToken]
	if !ok {
		return 0, 0, fmt.Errorf("unsupported hotkey key %q in %q", keyToken, spec)
	}
	return code, mods, nil
}
