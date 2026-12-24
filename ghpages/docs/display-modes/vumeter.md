# VU Meter

A live level meter for whatever the machine is playing: segmented LEDs by default, or a solid bar or a swinging needle. The meter rises fast, falls slowly, and holds a peak marker before it drops.

<!-- snapshot-hero:start -->
<!-- snapshot-hero:end -->

## Quick Start

```sh
cyberhudctl display set 0 vumeter
```

## How It Works

The mode connects to the PulseAudio server (or PipeWire's PulseAudio-compatible server) over its local socket and meters the monitor of the default output, so it shows what is playing, not what the microphone hears. cyberhud speaks the protocol itself, so nothing beyond the audio server needs to be installed.

The server reduces the audio to one peak value per channel about 25 times a second. The mode places each value on a decibel scale from -48 dB (empty) to 0 dB (full scale) and smooths it: the meter rises within a few hundredths of a second and falls over about half a second. A peak marker stays where the loudest recent reading was for about a second, then drops.

A mono or stereo source is shown as one or two channels. Two channels are labelled L and R when the label fits. A tall, narrow panel draws vertical bars side by side; any other panel stacks horizontal bars.

When nothing is playing, the meter rests empty. If no audio server can be reached, the panel says "NO AUDIO SERVER" and the mode retries every few seconds, so it recovers by itself when the server starts. Slow panels (e-paper) show the reading as it is when the screen refreshes, with no smoothing or peak hold.

The mode only needs the audio server's socket for the user running cyberhud. When cyberhud runs as a system service, point it at the right server with the `PULSE_SERVER` environment variable (for example `unix:/run/pulse/native`).

## Options

--8<-- "_generated/options/vumeter.md"

The sub-styles are:

- **segmented LEDs** (the default when `substyle` is empty): each channel is a row of lit cells, green through amber to red.
- **bar**: each channel is a solid bar with the same green-to-red zones across its fill.
- **needle**: each channel is a dial with a needle over a dark wedge, with zone ticks near the top of the scale.

With a sub-style set, each region draws the style of that sub-style that best fits its size and capability. Leaving `substyle` empty lets the mode pick the best style for each region.

Configure options via the CLI:

```sh
cyberhudctl display vumeter substyle=<value>
```

## CLI Examples

Activate the vumeter mode on the main region:

```sh
cyberhudctl display set 0 vumeter
```

Show the needle presentation:

```sh
cyberhudctl display vumeter substyle=needle
```

Query current vumeter mode settings:

```sh
cyberhudctl display vumeter
```

## Panel Compatibility

The vumeter mode works on every panel the system mode supports.

| Capability | Behavior |
|---|---|
| ColorFast / ColorSlow | Green, amber and red zones on a dark track, white peak marker |
| GrayscaleFast / GrayscaleSlow | The same zones in gray levels |
| MonoFast / MonoSlow | White segments or bar; position carries the level |

## Actions

The vumeter mode advertises one action. Bind it to a panel input as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Next style | `next_style` | Switch to the next sub-style |

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [CPU](cpu.md): live per-core CPU load
- [Gauges](gauges.md): arc gauges for system values
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands
<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
