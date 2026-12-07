# QR Code

The qrcode display mode shows labelled QR codes, one at a time, cycling through the ones you have configured. A code can carry a WiFi join, a link, a contact card, an authenticator enrolment, or plain text. Three kinds are generated from the device itself: its web UI address, a join code for the WiFi network it is on, and an SSH address.

## Quick Start

```sh
cyberhudctl display set 0 qrcode
cyberhudctl display qrcode add host-url label=Web UI port=8080
cyberhudctl display qrcode add wifi label=Guest WiFi ssid=CyberNet password=correct-horse
```

## How It Works

Each code has a label, a kind, and the kind's fields. The mode shows one code at a time with its label beside or beneath it, for `dwell_ms` milliseconds, then moves to the next. Left and Up step back, Right and Down step forward, and stepping restarts the dwell so the code just chosen gets its full time. With one code configured it stays up.

The code is always drawn dark on light, with its quiet zone, at a whole number of pixels per module so every module is a crisp square. The panel's own colors do not apply: a phone scanner reads dark on light on every panel. The mode picks the layout that draws the code largest, and shrinks the label font before it shrinks the code. A label too wide for the panel wraps at spaces. When the panel is too small for the label as well, the code is drawn alone.

Slow (e-paper) panels never change code faster than every 30 seconds, whatever `dwell_ms` says, because their refresh is slow and wears the panel.

### Kinds

Fixed kinds build their payload from the fields you give. Auto kinds read the device each time the code is shown, so they follow an address or network change.

| Kind | Fields (* required) | Payload |
|------|---------------------|---------|
| `text` | `text`* | The text. |
| `url` | `url`* | The address. `https://` is added when no scheme is given. |
| `wifi` | `ssid`*, `password`, `security`, `hidden` | A WiFi join. `security` is WPA, WEP or nopass and defaults to WPA with a password, nopass without. |
| `vcard` | `name`*, `phone`, `email`, `org`, `url` | A contact card. |
| `totp` | `secret`*, `account`*, `issuer` | An authenticator enrolment. `secret` is base32. |
| `host-url` | `scheme`, `port`, `path` | This device's address. `scheme` is http or https and defaults to http. |
| `host-wifi` | `ssid`, `password`, `security`, `hidden` | Join the network the device is on. The device cannot read the password, so give it for a secured network. `ssid` is read from the device when empty. |
| `host-ssh` | `user`, `port` | `ssh://user@address`. `user` defaults to the account cyberhud runs as. |

`host-url` and `host-ssh` use the device's primary IPv4 address, or its hostname when it has none. `host-wifi` shows "not on wifi" until the device has joined a network.

### Editing the codes

The console splits a line on spaces and has no quoting, so a word with no `=` continues the previous value: `label=Guest WiFi ssid=Guest Net` has the label "Guest WiFi" and the ssid "Guest Net". Labels are printable ASCII, up to 24 characters, because the panel fonts have no other glyphs.

| Command | Effect |
|---------|--------|
| `qrcode add <kind> label=<text> [field=value ...]` | Append a code. Fixed kinds are checked when added. |
| `qrcode remove <number or label>` | Remove a code. |
| `qrcode clear` | Remove every code. |
| `qrcode list` | List the codes in order. |
| `qrcode kinds` | List the kinds and their fields. |

The codes are saved with `freeze policy`, along with the options below. They hold secrets (WiFi passwords, authenticator secrets), so the saved policy file holds them in plain text.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Visual presentation style. | | Resolution-specific style names |
| `dwell_ms` | int | Milliseconds each code stays up before the next. Slow panels never go below 30000. | 8000 | |
| `ec_level` | string | Error correction: higher survives more damage but draws smaller modules. | medium | low, medium, quartile, high |

## CLI Examples

Add a contact card:

```sh
cyberhudctl display qrcode add vcard label=Ada name=Ada Lovelace email=ada@example.org
```

Show a device address over HTTPS with a path:

```sh
cyberhudctl display qrcode add host-url label=Console scheme=https port=8443 path=ui
```

Join the network the device is on, for a secured network:

```sh
cyberhudctl display qrcode add host-wifi label=Join Us password=correct-horse
```

Change codes every five seconds, with the most error correction:

```sh
cyberhudctl display qrcode dwell_ms=5000 ec_level=high
```

Remove a code by label or number:

```sh
cyberhudctl display qrcode remove Guest WiFi
cyberhudctl display qrcode remove 2
```

## Panel Compatibility

The mode has a style for every panel size in each of the six capability classes. LED matrices smaller than a 21-module code (13x9, 15x7, 16x8) cannot show one and are not supported.

| Capability | Behavior |
|------------|----------|
| MonoSlow, GrayscaleSlow, ColorSlow | E-paper. Changes code no faster than every 30 seconds. |
| MonoFast, GrayscaleFast, ColorFast | Changes code every `dwell_ms`. |

A small panel draws the code at one pixel per module, which a phone reads only at a short distance. A longer payload or a higher `ec_level` makes the code denser, and so smaller on the same panel. On a 128x32 strip a short payload fits, and a WiFi join or a vCard does not scan reliably.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [WiFi](wifi.md) — shows the signal and details of the network the device is on
- [Cycle](cycle.md) — auto-cycles through modes

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
