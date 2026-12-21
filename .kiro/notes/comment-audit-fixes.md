# Fixes from the documentation audit

Source: `.kiro/notes/comment-audit.md` (passes 1-28). Comment and doc corrections are already made. This list is what is left: code problems the audit exposed, dead or inert code, and documentation work that needs a decision or a larger edit.

## Status

Done (build and vet clean; tests for the touched packages pass):

- 1.1 ticker font panic: `tierselect.KnownFamily`; `TextHints.Face` uses `TrySelect`; ticker resolves unknown families to spleen with a warning; the policy codec refuses an unknown family. Tests in `ticker/source/font_family_test.go`.
- 1.4 `storage` and `serial` sampling loops are reference counted (tests added).
- 1.5 withdrawn: `PanelHints` also holds construction-time hints, so serial's field behaves the same.
- 1.6 `revealStartIndex` BottomRight returns the corner tile (test added).
- 1.9 `TextHints.Capability` doc now says the PNG panel is the exception (it is where snapshots read the capability).
- 2.4 `WithPadding` and its property test removed.
- Series 3: removed `FitnessPostApply`, `BootStatusLabel`, `Signature`/`SignatureOf`, `WriteTick`, `DefaultReadTimeout`, `GetPanelName`, `ticker styles.BorderInset`, `testpattern.RenderCacheKey`, `wifi LinkQuality`/`signalToQuality`, serial `ScrollOffset` and `rawView`'s unused parameter, the `testfonts` sample constants, the image `ScaleToFit` aliases. 3.1 `tiersDown` is `modekit.TiersDown` (stemma keeps a wrapper adding its TierNormal fallback).
- 5.1 `hardware.md` lists all 33 registered panels.
- 5.2 boot-config flags documented in `setup.md`; `waveshare-triple-screen` now declares `dtoverlay=spi1-1cs`.
- 5.3 `1-full` in the `cyberhudctl` usage text and `cli.md`.
- 5.5 `build.md` Makefile table complete; `regions.md` explains `SkipCycle`; attract summaries in `attract-modes.md` and `index.md` match the catalog.

Not done from this series, and why:

- `Region.UpdateMode` and the dead secondary-group logic are still there: the first has many test callers, the second is the same layout copied into five modes (menu, stemma, clock, gpio_control, dashboard), so it needs one shared helper, not a deletion.
- `modekit.AllEmptyItems` has no callers (found while moving `tiersDown`); delete with the next batch.
- The Snapshot fields `Desired`, `Loading`, `Loaded`, `ActiveTargets`, `TotalTargets` in `systemd/source` are now read by nothing; they are still polled. Removing them means changing the polling code.

Decisions executed:

- 1 and 2: the inert `font` option is gone from cpu, gpio_control, load, pager, schedule, serial, storage, system, thermal and zmq; thermal also lost `show_led`, `show_refresh_bar` and `View.Refresh`. Load now has no options. Unknown keys are ignored when a saved policy restores, so old configs still load. Every other mode's keys were checked and have readers. Docs and the `cyberhudctl` fixture are updated.
- 3: the menu has a `select` action (first in its list). A mode can ask for a region switch through `modeapi.SwitchRequester`; `RegionInputDispatcher` collects it after `Invoke` and switches with `CauseInput`. Docs updated.
- 4: docs already described boot -> systemd -> dashboard; `menu.md`, QUICKSTART and the `resolveDefaultMode` comment now say the menu is the default only for non-boot regions with input.
- 5: `pngpanel` default mono threshold is `driver.MonoThreshold >> 8` (48), so snapshots match 1-bit hardware. `TestProperty_GrayscaleLuminance` now uses the integer weights the code uses.
- 6: left alone, as instructed.
- 7: cyan defaults kept. `ticker.md` was wrong (emerald missing, "falls back to cyan"); fixed. `clock.md` was correct.
- 8: `.github/skills/style-layout/SKILL.md` now matches `.kiro/skills/style-layout/SKILL.md`; both gained the Z-depth and ASCII-only sections.
- 9: `textbox.Clip` is now the zero value, so it is the default overflow. `testwidgets/showcase.go` still passes `Truncate` explicitly.
- 10: `Surface.SetFontID` logs each unknown ID once and falls back; the renderer's duplicate logging was removed.
- 11: `adafruit_2_13_ssd1680_landscape` -> `adafruit_2_13_ssd1680`; clock `styles_800x600.go` -> `styles_800x480.go` (the old `styles_800x480.go`, which held 480x800 styles, is now `styles_480x800.go`); `examples/eink-kiosk.json` -> `slow-panel-kiosk.json`.
- 12: generated headers and emitters say `buildtools/fontgen` and `buildtools/gen-icons`.
- Goldens regenerated (`display/modes/all` actions, `internal/baseline`, `runtime/console`); `TestConsoleServer_FreezeUsage` expectation updated.

- 13: no "e-paper"/"e-ink" remains under `display/`, `examples/` or `buildtools/`. The 2,078 repeated "e-paper panel with slow refresh" headers became "slow panel" and the rest were reworded to "slow panel" phrasing, using literal string replacements (user-approved one-off script).

Remaining test failures in the wider run, none caused by this work: Windows only, `launch/source` (process tests) and `runtime/host` `TestUSBDevicesFromFakeSysfs` (a `:` in a directory name).

---

Each item has an ID, where it is, what to do, and a tag:

- **[ready]** the fix is clear and local.
- **[decide]** needs a decision from you first.
- **[verify]** needs someone to run it on hardware or in the daemon before changing anything.

Order inside a series is the order to do them in. Run `go build ./...`, `go vet` on touched packages and the package tests after each series, not after each item.

---

## Series 1: Crashes and wrong behaviour in running code

### 1.1 Ticker `font=<unknown>` panics the frame path [ready]
- Where: `display/modes/ticker/source/format.go` `resolveDirectiveFont`, `display/surface/textlayout/hints.go` `TextHints.Face`, `display/surface/tierselect/tierselect.go` `Select`.
- Problem: `hints.Face(family, tier)` calls `Select`, which panics for a family with no registered variants. `resolveDirectiveFont` says it falls back to spleen for an unrecognized family. `display ticker font=ascii-5x7` (the old documented example) reaches that panic.
- Fix: make `TextHints.Face` use `tierselect.TrySelect` (it never panics and returns a usable face), and have `resolveDirectiveFont` take the fallback when the returned face's family differs from the one asked for. Keep `Select`'s panic contract and its tests.
- Also: validate the family in the ticker policy codec (`spleen`, `terminus`, `cozette`, `matrix`) so `ticker font=bogus` is rejected at the console instead of stored.
- Test: ticker with an unknown directive font and with an unknown policy font renders a row and reports `FontWarning`.

### 1.2 Sharp memory panels get no VCOM keep-alive [verify]
- Where: `hardware/driver/sharpmem/sharpmem.go`, `display/region/flush.go`.
- Problem: the driver documents that VCOM must toggle at least about once a second even when idle. It toggles only inside `DrawImage` and `clear`, and `flush.go` skips a frame identical to the last one sent. A static screen therefore sends nothing, which risks DC bias in the glass.
- Fix options: (a) a keep-alive in the driver (a goroutine that resends the last frame, or just a VCOM-only transfer, once a second while idle); (b) a per-panel "always flush" flag in the flush path. (a) keeps the rule next to the hardware fact.
- Needs: someone with the panel to confirm a toggle-only transfer is accepted, and the drivers-frozen rule lifted for this one driver.

### 1.3 Cycle with default `regions` may advance once and stop [verify]
- Where: `display/modes/cycle` (`advanceSkippingSelf`, `instance.go` `tick`).
- Problem: with the default `regions` (the activating region only), the first advance switches that region away from cycle, which deactivates the cycle instance.
- Do first: run `display set 0 cycle` on a build and watch. If confirmed, the fix is a design choice: cycle must not cycle itself by default, so default `regions` should mean "all other regions", or cycling the same region should be rejected with an error naming the fix.

### 1.4 `storage` and `serial` sampling loops are not reference counted [ready]
- Where: `display/modes/storage/source`, `display/modes/serial/source` (`Activate`/`Deactivate`). `stemma` already does this with `Acquire`/`Release`, and `launch` with a holder count.
- Problem: with two regions on `storage`, the first to leave stops sampling for the other.
- Fix: add a holder count (copy the `launch` launcher pattern), start on the first holder, stop on the last. Test: two activations, one deactivation, loop still running.

### 1.5 `serial` instance keeps construction-time hints [ready]
- Where: `display/modes/serial/instance.go` (`hints: env.Hints`).
- Problem: every other mode reads `displaymodes.PanelHints`; if hints refresh on resize, serial uses stale ones.
- Fix: embed `PanelHints` like the other instances.

### 1.6 `borderframe.revealStartIndex` BottomRight is off by one [ready]
- Where: `display/widgets/borderframe` `revealStartIndex`. BottomRight returns `cols+rows-3`, one before the corner tile (`cols+rows-2`).
- Fix: return the corner tile's index. No shipped option selects it (`border_animation=reveal` uses TopLeft), so risk is low; add a test for all four origins.

### 1.7 PNG snapshot panel thresholds mono at 128, hardware at ~48 [decide]
- Where: `hardware/panels/pngpanel` (`threshold := uint8(128)`), `driver.MonoThreshold = 0x3000`.
- Problem: a mid-gray that lights a real mono panel renders black in a snapshot, so mono snapshots can lie. The memory note about dim text vanishing on mono may rest on the 128 figure.
- Fix: use `driver.MonoThreshold` in pngpanel. Expect mono golden images to change; regenerate and review them.

### 1.8 E-paper polarity differs by driver [decide]
- Where: `ssd1680`, `ssd1681`, `epd4in26` (bright source pixel becomes ink) against `uc8179`, `ssd1681_tricolor` (dark source pixel becomes ink). `epd4in26` also uses its own luma and 0x8000 threshold. `ssd1681_tricolor`'s package doc claims the `uc8179` convention while saying the opposite.
- Problem: the same mode looks inverted on one e-paper panel and normal on another.
- Decide the intended look (modes draw bright on dark; paper is white, so "bright becomes ink" gives a dark-on-light picture). Then align the other two drivers, use `driver.Luminance`/`MonoThreshold` in `epd4in26`, and fix the doc. Drivers are frozen for tests, so this needs your sign-off and hardware to look at.

### 1.9 `pngpanel.TextHints` sets `Capability` [ready]
- Where: `hardware/panels/pngpanel`. `TextHints.Capability` says drivers must not set it (the region overwrites it).
- Fix: stop setting it in pngpanel, or correct the field doc. Check `snapshot.hintProviderFor`, which overrides it per category and may rely on it.

---

## Series 2: Options that do nothing

### 2.1 The `font` policy option [decide]
- Declared (`policykit.Font()`) but never read in `cpu`, `gpio_control`, `load`, `pager`, `schedule`, `serial`, `storage`, `system`, `thermal`, `zmq`. Only `ticker` reads it.
- Options: (a) remove the key and its `Policy.Font` field from those ten modes; saved policies that still carry `font` must keep loading (unknown keys already ignored? check `policykit` restore); (b) wire it, which means a per-mode meaning for a family. (a) is the smaller change and matches what the docs now say.
- If (a): delete the field, the `policykit.Field("font"...)`, the doc sentences I added saying "accepted but unused" (`system`, `cpu`, `load`, `gpio_control`, `serial`, `pager`, `thermal` pages), regenerate the options docs, update golden files.
- If keeping: change the help string `"Font selection (auto or a registered font ID)."` in code, which is wrong either way.

### 2.2 Thermal `show_led` and `show_refresh_bar` [decide]
- Read by no style (`thermal/source/{policy,model}.go`, `View.Refresh`). Same choice as 2.1: remove the two keys and `View.Refresh`, or draw the LED and the refresh bar the old docs described.

### 2.3 Menu has no select action [decide]
- `menu/menu.go`: `Destinations`, `StyleFramed`/`StylePlain` consts and `BorderBuilder` have no real readers; selecting an entry is not implemented. The catalog Summary still says "Interactive main menu for navigating top-level screens".
- Options: implement select (an action that switches to `Destinations()[cursor]`), or reword the Summary to "List of top-level screens" and delete the dead pieces.

### 2.4 `WithPadding` snapshot option [ready]
- `internal/snapshot/options.go`: stored, read by nothing, only its own test uses it. Delete the option, the `padding` field and `options_prop_test.go` usage.

---

## Series 3: Dead code to delete (the compiler will confirm each)

All [ready]. Delete, `go build ./...`, then `go vet` and the package tests.

| Item | Where |
|------|-------|
| `style.Registry.FitnessPostApply` / `fitnessPostApply` (keys on `"style"`, ticker has its own) | `display/style/registry*.go` and its tests |
| `BootStatusLabel` | `display/modes/systemd/source/helpers.go` |
| `Signature`, `SignatureOf` | `display/modes/systemd/source` |
| `attractkit.WriteTick` | `display/modes/attractkit` |
| `Region.UpdateMode` | `display/region` |
| `LinkQuality`, `signalToQuality`, `clampSignal` use (write-only) | `display/modes/wifi/source` |
| `DefaultReadTimeout` | `display/modes/serial/source/policy.go` |
| `sampleUpper/Lower/Digits/Symbols` | `display/modes/testfonts/testfonts.go` |
| `source.GetPanelName` | `display/modes/dashboard/source` |
| dead secondary-group logic (`includeSecondary`, `groupGap`) | `dashboard/styles/bespoke.go` `buildMonoSlow800x480Style` |
| `ScaleToFit`, `ScaledDimensions` aliases used only by tests | `display/modes/image/render.go` |
| `styles.BorderInset` | `display/modes/ticker/styles` |
| `testpattern.RenderCacheKey` | `display/modes/testpattern` |
| `Snapshot.ScrollOffset` (never set) | `display/modes/serial/source/data.go` |
| `rawView`'s unused `static` parameter | `display/modes/serial` |

Keep (decided): `svgrender` (future use). Drivers `max7219` and `ht16k33` are registered with no panel; keep unless you want them gone.

### 3.1 `tiersDown` is copied three times [ready]
- `systemd/styles/ladder.go`, `stemma/styles/place.go` (adds an empty-result fallback), `storage/styles/bars.go`.
- Fix: one function in `display/modes/modekit` (the fallback version), delete the copies.

---

## Series 4: Code where design and docs disagree

### 4.1 Default mode and the menu [decide]
- `region/layout.go` picks `menu` when input is enabled, else `dashboard`, but screen 0 always starts in `systemd` and its handoff goes to the dashboard (`systemd/instance.go` `Next`). The menu is reached only by `display set` or a binding.
- Decide what the intended boot path is, then align `README`, `QUICKSTART`, `setup.md`, `menu.md` and the `StandardPolicy` comment. If the handoff should follow `layout.go`, change `Next`.

### 4.2 `textbox` default `Overflow` is `Truncate` [decide]
- The ASCII-only faces have no U+2026, so the default draws tofu. `usb` and `wifi` set `Clip`. Change the default to `Clip` (check `testwidgets/showcase.go` and golden snapshots), or keep it and document it (the doc already says so).

### 4.3 `testpattern` sizes grids with `hints.Baseline()` but draws with `fontpkg.Default()` [ready]
- Use the baseline face for both, or the default for both.

### 4.4 `Surface.SetFontID` silently falls back to the default face [decide]
- Callers get only a bool. Either log once per ID, or return an error. Check callers first (`region_renderer.go`).

### 4.5 Directory and file names [decide]
- `hardware/panels/adafruit_2_13_ssd1680_landscape` (the panel is native portrait; "landscape" is a variant name).
- `display/modes/clock/styles/styles_800x600.go` holds the 800x480 style.
- `examples/eink-kiosk.json` (referenced from `examples/README.md`).
- Renames touch imports and docs; do them in one commit each.

---

## Series 5: Documentation work still open

### 5.1 `getting-started/hardware.md` panel table lists 14 of about 39 panels [ready]
- Add a row for each registered panel with a page (controller, resolution, color mode, refresh, inputs). The data is in each page's "Display Characteristics" table and `hardware/panels/*/panel.go`. Or generate the table like the pin tables (`_generated/pins`) so it cannot drift again.

### 5.2 Boot-config flags are undocumented [ready]
- `-boot-config`, `-boot-config-apply`, `-boot-config-file` appear nowhere in the docs, README or QUICKSTART. Add a short section to `getting-started/setup.md` and `reference/build.md` (or the CLI flag list), and a row in `json-config.md` noting they have no config key.
- Related: only `pimoroni-hyperpixel-4-0` declares `BootConfig`. Declare `dtoverlay=spi1-1cs` for `waveshare-triple-screen` so the tool can add it, and say so on its pages.

### 5.3 `display layout <screen> 1-full` preset [ready]
- `region.PresetFull` exists and resets a screen, but `cyberhudctl` usage text and `reference/cli.md` omit it. Add it to both.

### 5.4 Remaining copied capability tables [ready]
- Still carry "(WxH, ...)" size lists with unsourced claims: `cpu`, `load`, `ticker`, `schedule`, `systemd`, `pager`, `zmq` pages (rows read as accurate for `ticker`, `schedule`, `systemd`, `pager`, `zmq`; sizes unverified). Replace each table with a behaviour sentence as done for the other pages, or generate the size list from the registry.

### 5.5 Smaller doc items [ready]
- `reference/build.md`: Makefile target table lists a subset (no `race`, `check-binary`, `mutate`, `snapshots`, `gifs`, `docs-preview`, `website-*`).
- `getting-started/regions.md`: say `next` and `prev` skip modes the catalog marks `SkipCycle`.
- `attract_*` summaries in `display-modes/index.md` and `attract-modes.md` differ from each other and from the catalog; make them the catalog text (compare each).
- `menu.md`: stop saying entries are "selectable" until 2.3 is decided; the display is rebuilt every tick and the pixel diff drops unchanged frames.
- `ticker/source/format.go` `FormatDirective` doc: mention the `scaling=fit` branch (check, it may be done).
- `systemd/styles/styles_*.go` (31 files, about 170 functions): each says "see the file comment for examples" but the file comment is one line; point them at `styles/pattern.go`. A hand sweep, not a script.
- testfonts catalog Summary "Cycles through all registered fonts" overstates it; reword to "Steps through the panel's font tiers". Regenerate docs and update golden output.

### 5.6 `.github/skills/style-layout/SKILL.md` [decide]
- An older, divergent copy of `.kiro/skills/style-layout`. It names `clock/styles/core.go` as the reference, `Items`, `Tiers`, `FontIDs` and `resolveTierFonts` (gone). Sync from `.kiro` or delete it.

### 5.7 Generated-code headers [decide]
- Generated files say `// Code generated by tools/fontgen` / `tools/gen-icons`, but the tools live in `buildtools/`. Fix `buildtools/fontgen/codegen/emitter.go` and `buildtools/gen-icons/constants.go`, their tests, then regenerate every `gen_*.go`. Mechanical but touches many files; do it alone.

---

## Series 6: House-style and wording decisions

### 6.1 Cyan defaults [decide]
- The house style says no cyan. Current uses: `clock` default `fgcolor` "cyan"; `ticker` default `accent` "cyan"; `attract_cube` `base_color` "cyan"; `serial` sparkline `{0,200,200}` and header `0x50C8FF`; `zmq` newest-message `0x4FD6FF` (doc says "cyan accent"); `gpio` board map SPI bus hue; `examples/*.json`; docs naming cyan as the default (`clock.md`, `ticker.md`, `wifi.md` example).
- Pick replacements (amber is the schedule mode's accent), change defaults, update docs, saved policies that stored the old default keep their value.

### 6.2 "e-paper" / "e-ink" wording [decide]
- About 700 comments under `display/`, `examples/`, `buildtools/` still say e-paper (mostly per-panel `styles_WxH.go` headers, "e-paper-safe" in wifi and serial). The memory rule says the concept is "slow panel". Choices: bulk reword by hand-reviewed sweeps per mode, or accept it in hardware-facing places (drivers, panel pages) and reword only `display/`.
- Do not do this with a script (standing rule); budget it as several mode-by-mode passes.

---

## Suggested order

1. **1.1, 1.4, 1.5, 1.6, 1.9** and **3, 3.1**: local, testable, no decisions.
2. **5.1, 5.2, 5.3, 5.5**: documentation, no decisions.
3. Decisions for you: **2.1, 2.2, 2.3, 4.1, 1.7, 1.8, 6.1, 5.6**. Each unblocks a group of edits.
4. After decisions: the edits they unlock, then **5.4, 5.7, 6.2**.
5. Needs hardware or a running daemon: **1.2, 1.3, 1.8**.

Already done and not on this list: all comment and doc corrections in passes 1-28, the `attract_geometric` fragment lookback fix, spec-citation removal, `RenderCacheKey` doc references.
