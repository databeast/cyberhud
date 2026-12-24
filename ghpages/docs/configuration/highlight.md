# Selection Highlight

Every display mode that shows a list with a selection (today, the [menu](../display-modes/menu.md)) can animate its selected row. The effects are configured with the same `highlight_*` keys on every mode and drawn by the display framework rather than by the mode, so they look and behave the same everywhere. A mode with no list accepts the keys and draws nothing for them.

There are two effects, and each is one named type:

- The **select** effect plays once on the row the selection moves to.
- The **idle** effect runs on the selected row while it rests, from the moment the select effect finishes.

The row a list opens with plays no select effect; its idle effect runs from the first frame.

## Select effects

| Effect | Look |
|--------|------|
| `none` | The row is highlighted at once. |
| `decrypt` | The label resolves out of scrambled glyphs, left to right. |
| `typewriter` | The label types in, one character at a time. |
| `flicker` | The label strikes like a neon tube, stuttering before it holds steady. |
| `sweep` | The highlight bar wipes in from the left. |

## Idle effects

| Effect | Look |
|--------|------|
| `none` | The row holds still. |
| `pulse` | The label slowly dims and returns. |
| `flicker` | The label stutters briefly every few seconds. |
| `scan` | A thin line crosses the highlight bar, over and over. |

## Options

--8<-- "_generated/options/_highlight.md"

## `auto`: let the display mode decide

Every key accepts `auto`, and every key starts there: the display mode decides. Each key resolves on its own, first match wins:

1. The value you set for that mode.
2. The default of the mode's active style.
3. The mode's own default. The menu decrypts the label as the selection lands and pulses it while it rests.
4. The global default: no effects.

Setting a key back to `auto` clears your value. Only values you set are saved by `freeze policy`.

## Examples

Sweep the bar in on the menu, then scan it:

```bash
cyberhudctl display menu highlight_select=sweep highlight_idle=scan
```

Make the menu's selection strike like a neon tube:

```bash
cyberhudctl display menu highlight_select=flicker
```

Turn the menu's effects off:

```bash
cyberhudctl display menu highlight_select=none highlight_idle=none
```

## Panel behavior

- Slow panels never animate: they draw the selected row plain.
- On monochrome panels, fading effects (`flicker`, `pulse`) dissolve through an ordered dither of fully on or off pixels, since a gray label would vanish.
- On a fast panel, a mode with a highlight effect on renders at the animation rate, so the effect plays smoothly even in a mode that otherwise redraws only on input. Slow panels keep their mode's own rate.
- No effect moves the row or changes the list's layout. `decrypt` keeps the label's length while it resolves.
