# Keyboard

A USB or Bluetooth keyboard can be an input, bound like a panel's buttons. It is off by default.

## Setup

The daemon reads keyboards through `/dev/input`, which only the `input` group may open. Add the daemon's user to it and restart the daemon:

```sh
sudo usermod -aG input <daemon-user>
```

Then enable the keyboard in the config file (or start the daemon with `-keyboard`):

```json
{
  "keyboard": {
    "enabled": true,
    "keys": ["KEY_UP", "KEY_DOWN", "KEY_ENTER"]
  }
}
```

If the daemon cannot open a device, it logs the path once and keeps running without it.

## Grabbing

The daemon holds a keyboard exclusively while it is **grabbed**: no other program on the host, including the login console, sees the keys.

| State | What the daemon does with the keyboard |
|-------|----------------------------------------|
| Not grabbed | Reads the grab chord and nothing else. No other key goes to any input or mode. |
| Grabbed | Holds the keyboard exclusively. Configured keys act as inputs. The chord still works. |

The keyboard starts not grabbed. Start it grabbed with `grab_on_start` in the config, or `-keyboard-grab` on the command line. Change the state while the daemon runs with any of:

- The grab chord, which toggles it: **Left Ctrl + Left Alt + G** by default. Set `grab_chord` to change it.
- `cyberhudctl keyboard grab`, `keyboard release` or `keyboard toggle`.

The daemon releases the keyboard when it stops, and when the keyboard is unplugged or disconnects. A keyboard that returns takes the current state.

## Keys as inputs

A key is an input only if it is listed in `keys`. Its input ID is its evdev name, such as `KEY_ENTER`. Bind it as you would a button:

```sh
cyberhudctl input bind KEY_ENTER press global:next
cyberhudctl input bind KEY_ENTER long global:pause
cyberhudctl input bind KEY_UP press active:next_style
cyberhudctl freeze bindings
```

A key has no starting binding, and the starting bindings do not include keys. It does nothing until you bind it. Keys have the same `press`, `long` and `double` gestures as a button, and the web UI lists them with the panel's inputs. Held-key auto-repeat is ignored.

Key names are the Linux `KEY_` names, in upper case: `KEY_A` … `KEY_Z`, `KEY_0` … `KEY_9`, `KEY_F1` … `KEY_F24`, `KEY_UP`, `KEY_DOWN`, `KEY_LEFT`, `KEY_RIGHT`, `KEY_ENTER`, `KEY_ESC`, `KEY_SPACE`, `KEY_TAB`, the keypad keys and others. The `KEY_` prefix is optional in the config. A key the daemon has no name for can be written `KEY_<code>`, with the numeric evdev code.

## Status

```sh
cyberhudctl keyboard
```

The reply is JSON: whether the keyboards are grabbed, the chord's key names, and each open keyboard with its path, name and whether the daemon holds it. A keyboard can be listed as not held while the daemon is grabbed, when another program already holds it.
