package keyboard

import (
	"fmt"
	"strings"
)

// Code is a Linux evdev key code (linux/input-event-codes.h).
type Code uint16

// Codes the package refers to by name.
const (
	KeyA     Code = 30
	KeyEnter Code = 28
	KeySpace Code = 57
)

// names are the key names the config and bindings use: the evdev constant
// names, in full, so "KEY_ENTER" is the same text a developer finds in the
// kernel headers and in evtest.
var names = map[Code]string{
	1: "KEY_ESC", 2: "KEY_1", 3: "KEY_2", 4: "KEY_3", 5: "KEY_4", 6: "KEY_5",
	7: "KEY_6", 8: "KEY_7", 9: "KEY_8", 10: "KEY_9", 11: "KEY_0",
	12: "KEY_MINUS", 13: "KEY_EQUAL", 14: "KEY_BACKSPACE", 15: "KEY_TAB",
	16: "KEY_Q", 17: "KEY_W", 18: "KEY_E", 19: "KEY_R", 20: "KEY_T",
	21: "KEY_Y", 22: "KEY_U", 23: "KEY_I", 24: "KEY_O", 25: "KEY_P",
	26: "KEY_LEFTBRACE", 27: "KEY_RIGHTBRACE", 28: "KEY_ENTER",
	29: "KEY_LEFTCTRL", 30: "KEY_A", 31: "KEY_S", 32: "KEY_D", 33: "KEY_F",
	34: "KEY_G", 35: "KEY_H", 36: "KEY_J", 37: "KEY_K", 38: "KEY_L",
	39: "KEY_SEMICOLON", 40: "KEY_APOSTROPHE", 41: "KEY_GRAVE",
	42: "KEY_LEFTSHIFT", 43: "KEY_BACKSLASH", 44: "KEY_Z", 45: "KEY_X",
	46: "KEY_C", 47: "KEY_V", 48: "KEY_B", 49: "KEY_N", 50: "KEY_M",
	51: "KEY_COMMA", 52: "KEY_DOT", 53: "KEY_SLASH", 54: "KEY_RIGHTSHIFT",
	55: "KEY_KPASTERISK", 56: "KEY_LEFTALT", 57: "KEY_SPACE",
	58: "KEY_CAPSLOCK",
	59: "KEY_F1", 60: "KEY_F2", 61: "KEY_F3", 62: "KEY_F4", 63: "KEY_F5",
	64: "KEY_F6", 65: "KEY_F7", 66: "KEY_F8", 67: "KEY_F9", 68: "KEY_F10",
	69: "KEY_NUMLOCK", 70: "KEY_SCROLLLOCK",
	71: "KEY_KP7", 72: "KEY_KP8", 73: "KEY_KP9", 74: "KEY_KPMINUS",
	75: "KEY_KP4", 76: "KEY_KP5", 77: "KEY_KP6", 78: "KEY_KPPLUS",
	79: "KEY_KP1", 80: "KEY_KP2", 81: "KEY_KP3", 82: "KEY_KP0",
	83: "KEY_KPDOT", 86: "KEY_102ND", 87: "KEY_F11", 88: "KEY_F12",
	96: "KEY_KPENTER", 97: "KEY_RIGHTCTRL", 98: "KEY_KPSLASH",
	99: "KEY_SYSRQ", 100: "KEY_RIGHTALT", 102: "KEY_HOME", 103: "KEY_UP",
	104: "KEY_PAGEUP", 105: "KEY_LEFT", 106: "KEY_RIGHT", 107: "KEY_END",
	108: "KEY_DOWN", 109: "KEY_PAGEDOWN", 110: "KEY_INSERT",
	111: "KEY_DELETE", 113: "KEY_MUTE", 114: "KEY_VOLUMEDOWN",
	115: "KEY_VOLUMEUP", 119: "KEY_PAUSE", 125: "KEY_LEFTMETA",
	126: "KEY_RIGHTMETA", 127: "KEY_COMPOSE", 139: "KEY_MENU",
	163: "KEY_NEXTSONG", 164: "KEY_PLAYPAUSE", 165: "KEY_PREVIOUSSONG",
	183: "KEY_F13", 184: "KEY_F14", 185: "KEY_F15", 186: "KEY_F16",
	187: "KEY_F17", 188: "KEY_F18", 189: "KEY_F19", 190: "KEY_F20",
	191: "KEY_F21", 192: "KEY_F22", 193: "KEY_F23", 194: "KEY_F24",
}

var codes = func() map[string]Code {
	m := make(map[string]Code, len(names))
	for c, n := range names {
		m[n] = c
	}
	return m
}()

// Name is the evdev constant name of c, such as "KEY_ENTER". A code the
// package has no name for is "KEY_<number>", which ParseCode accepts back.
func (c Code) Name() string {
	if n, ok := names[c]; ok {
		return n
	}
	return fmt.Sprintf("KEY_%d", uint16(c))
}

// ParseCode reads a key name: "KEY_ENTER", "key_enter" or "ENTER", or
// "KEY_<number>" for a code the package does not name.
func ParseCode(s string) (Code, error) {
	n := strings.ToUpper(strings.TrimSpace(s))
	if !strings.HasPrefix(n, "KEY_") {
		n = "KEY_" + n
	}
	if c, ok := codes[n]; ok {
		return c, nil
	}
	var num uint16
	if _, err := fmt.Sscanf(strings.TrimPrefix(n, "KEY_"), "%d", &num); err == nil && num > 0 && fmt.Sprintf("KEY_%d", num) == n {
		return Code(num), nil
	}
	return 0, fmt.Errorf("unknown key %q", strings.TrimSpace(s))
}

// Names is every key name the package knows, in code order.
func Names() []string {
	var out []string
	for c := Code(0); c < 256; c++ {
		if n, ok := names[c]; ok {
			out = append(out, n)
		}
	}
	return out
}
