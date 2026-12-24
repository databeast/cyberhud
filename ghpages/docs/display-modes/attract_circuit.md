# Attract Circuit Growth

Copper traces grow across a dark circuit board from a few seed pads. They run straight, jog at 45 degrees, fork and end in pads, and freshly laid copper glows amber. Once the board has grown, pulses of light run outward along the traces from the seed pads, splitting at every fork.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/attract_circuit/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


The scene loops: a board grows over the first part of the run, then holds, pulses still running, for the rest of the dwell. It then leaves through a piece of old-screen theatre (a CRT tube switching off, a signal tearing apart, a dissolve), and a new, different board grows after it. While it plays it has a phosphor glow and colour fringes, CRT scanlines with a slow rolling band, and the signal glitches now and then. The board takes about ten seconds to grow, so a longer `dwell` is a longer hold.

## Options

--8<-- "_generated/options/attract_circuit.md"

## CLI Examples

Query the current options:

```sh
cyberhudctl display attract_circuit
```

Hold each board for a minute:

```sh
cyberhudctl display attract_circuit dwell=60
```

Keep the scene but drop the glitching:

```sh
cyberhudctl display attract_circuit glitch=false
```

## Panel Compatibility

- **Color TFT**: every effect, in copper and amber.
- **Grayscale**: as color, without the colour fringes.
- **Monochrome OLED**: the scene in simplified form, drawn in white on black with dithered fades and transitions. Unlit traces on the smallest panels are dotted so a pulse still reads. No glow, fringes or scanlines.
- **MonoSlow**: one still of a grown board with a pulse in flight, in white on black, changed at most every 30 seconds (or `dwell`, if longer).
- **GrayscaleSlow**: the same still in grays, with the phosphor glow.
- **ColorSlow**: the same still in copper and amber, with the glow and colour fringes.
- **Small strips and LED matrices**: the grid coarsens to two pixels a cell; panels under about 48 pixels on a side show only traces, pads and pulses.

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [Attract Modes](attract-modes.md): overview of all attract/screensaver modes
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
