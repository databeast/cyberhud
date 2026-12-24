// Package keyboard reads USB and Bluetooth keyboards through Linux evdev,
// with no cgo.
//
// The [Manager] finds every keyboard under /dev/input (and any that appear
// later) and does two things with them. It always watches for the grab chord,
// a key combination that toggles the grab. While grabbed, the manager holds
// each keyboard exclusively (EVIOCGRAB), so nothing else on the host sees its
// keys, and reports the configured keys as [input.Edge]s, which the gesture
// recognizer treats like a panel's buttons. While not grabbed it reads
// nothing but the chord: no other key is passed on, to anything.
//
// A key's input ID is its evdev name, such as KEY_ENTER ([Code.Name]).
//
// Reading /dev/input needs the daemon's user to be in the "input" group.
package keyboard
