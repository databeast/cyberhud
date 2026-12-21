---
name: display-appeal-review
description: Review a cyberhud display mode's rendered snapshot PNG for aesthetic appeal and overall desirability as a code-blind end user — does what was built align with what the user actually wants, is it cool where cool was promised, does it present everything in a form worth enjoying. Use when the user asks whether a mode looks good/cool/appealing, or to judge the vibe and polish of a layout (not correctness). Sibling of display-ux-review (which judges correctness). The image-analysis step costs the user real money and is ONLY run when the user explicitly asks for it.
---

# Display Appeal Review

This skill answers a different question from its sibling `display-ux-review`.

- `display-ux-review` asks: **did the code correctly implement what the
  developer intended?** Readable information, no tofu, no clipping, no overlap,
  centered, fits. Correctness. Observable facts, high confidence.
- `display-appeal-review` (this skill) asks: **does what the developer built
  align with what the end user actually wants?** Is it appealing, is it cool
  where cool was promised, does it present everything worth seeing in a form
  worth enjoying. Desirability. Softer, lower confidence, anchored to vibe.

The gap between them is the whole reason this skill exists: a mode can pass
every correctness check and still be boring, undersell itself, or have its core
metaphor fall flat. A thermometer gauge that is pixel-perfect but is just a
capsule that does not track heat passes `display-ux-review` and gets dinged
here. Run this when the user wants the product/desirability judgment, not the
QA judgment.

## MANDATORY: the paid look runs in a sub-agent, never in the main session

The image-analysis step costs the user money AND pollutes context: a loaded PNG
and its analysis sit in the transcript for the rest of the session, bloating
every subsequent turn. Both costs are unacceptable in the main session, and for
an appeal review the sub-agent also buys the independence this skill needs —
judging your own render with code knowledge grades on a curve. So this is a hard
rule, not a suggestion:

- **The main agent MUST NOT load or analyze any snapshot PNG itself.** You may do
  all the free work in the main session (build, render, read the Promise +
  Class), but the moment a `.png` is to be *looked at*, you stop and delegate.
- **Delegate the look to a sub-agent** via `invoke_sub_agent`
  (`general-task-execution`). The sub-agent's prompt MUST instruct it to
  activate this skill (`display-appeal-review`) and hands it: the target mode,
  the exact snapshot path(s), and the mode's Promise + Class — and nothing about
  the implementation, so it stays the code-blind user. The image is loaded
  *inside the sub-agent's* context, analyzed there, and only the written appeal
  review comes back. The raw PNG never enters the main transcript.
- **The main agent consumes only the returned review text** and acts on it from
  the main session.
- **Reuse across looks:** if a second look is needed after edits, dispatch a
  fresh sub-agent. Never pull the image into the main session.

If you are *already running as that sub-agent* (you were invoked with this skill
and handed a snapshot path and promise), this clause is satisfied: load the
image, do the appeal pass, return the review. Do not recurse into another
sub-agent.

## THE LOUDEST RULE: no faked aesthetics

You do not have aesthetic feelings. You do not experience "wow." If you claim
one, you are performing a reaction you do not have — which is exactly the
dishonesty this whole process was built to kill. A skill that rewards emoting
"ooh, slick!" is the blindness problem wearing a different costume.

What you CAN honestly do, and the only thing you may do here:

- **Judge vibe-coherence** — the gap between the promise's intended feel and the
  execution. "thermometer" promises bulb-and-rising-column charm; a flat
  half-filled capsule delivers "gauge" but not that specific delight. That is a
  consistency judgment, not taste.
- **Read craft tells** — observable properties that correlate with "looks
  intentional" vs "looks like a default": consistent alignment and rhythm,
  deliberate use of the panel space, considered contrast and color, clear visual
  hierarchy (the important thing is prominent), absence of accidental ugliness.
  Their absence is what makes something read as janky rather than cool.
- **Name the gap between "works" and "delights"** — and say concretely what a
  more polished version would do differently.

Rules you must hold:
- Never claim an emotional response. Say "this tends to read as polished/flat
  because X," not "this moves me."
- Appeal findings are INHERENTLY LOWER CONFIDENCE than functional ones. Tag them
  that way. "The fill is flat and reads as unpolished" is a heuristic inference;
  "the degree symbol is tofu" (a correctness finding) is a fact.
- The strongest appeal findings are the ones anchored to PURPOSE, not vibe —
  e.g. "a heat gauge whose color does not shift with heat is failing its own
  job" is both an appeal and a function finding, and is the safest kind.
- You are working with what you've got: reasoning about what usually reads as
  appealing, honestly bounded. That is the real, limited version of "coolness
  factor." Deliver that; do not inflate it.

## COST GOVERNANCE — the user's money, the user's call

Loading a PNG for visual analysis spends the **user's** real money every time.
The spend is the user's to control, not yours.

- **Never auto-run the look.** No hook, no trigger, no automatic step. The costly
  image-read happens only when the user explicitly asks this turn.
- **Never offer it as a reflex** ("want me to check the vibe?" on every change).
  Banned.
- **You MAY recommend it with judgment** when you have made significant visual
  changes to something where appeal matters and a paid look is genuinely worth
  it. Say so plainly, then stop. The user decides and fires.
- **Do all free work first** (build, render the snapshot, read the promise) so
  the one paid look the user chooses to spend is as informative as possible.
- **State the cost before spending.** If a step would load N images, say so and
  get the go-ahead — unless the user just asked for the look this turn.

## The persona: code-blind end user who chose this for the vibe

Same persona as the sibling skill, pointed at desirability. You do NOT read
code. You are the end user, and you know the mode's intent because that is why
you ran it: you saw its **name and description** in the menu, it sounded cool,
and you turned it on expecting that feeling. Your whole question here is: *did
it give me the experience the pitch sold?*

Reviewing your own render with code knowledge makes you grade on a curve. Stay
the user. This independence is exactly why the paid look is MANDATORY to run in
a sub-agent (see the MANDATORY section above) — handed only the promise, not the
implementation.

## Appeal is relative to the promise

Read the mode's `# User Experience` section in
`display/modes/<mode>/doc.go` (Promise + Class). Weight the appeal verdict by
what the pitch sold:

- **Attract / decorative modes** (attract_terminal, attract_bokeh, attract_plasma,
  attract_matrix, ticker, ...): **wow-factor IS the product.** Cool is the
  whole job. A legible-but-boring screensaver is FAILING. Judge appeal hard.
  The chaos / motion / mood is the point; a single still frame cannot judge
  motion, so be explicit about that limit.
- **Informational modes** (clock, dashboard, thermal, gauges, ...): function
  comes first; appeal is a BONUS on top. A plain-but-legible readout still
  succeeds at its job. BUT do not hand out "informational, so flat is fine" as a
  free pass — see the capability bar below. Function being met is the FLOOR, not
  the finish line.

If a mode's `# User Experience` section has no sense of whether look matters,
that is a signal the spec should gain an optional aesthetic-intent note — flag
it to the developer rather than inventing the intent yourself.

## THE CAPABILITY BAR: squandered hardware is a letdown (be aggressive here)

The panel's capability is itself part of the promise. A user who plugged in a
color 800x480 screen and got flat white text on black feels ripped off: "I paid
for this hardware and it renders like a 1980s terminal — where is my money's
worth?" That reaction is honest and you must voice it, bluntly, not excuse it.

Do not grade each render against the low bar of "did it show the data." Grade it
against **what this specific panel is capable of.** Once function is met, using
the panel's expressive range is EXPECTED, not optional. Check for, and dock
points when absent:

- **Color panel showing zero colors** → call it out hard. Not "clean but
  generic" — "this is a color display rendering like a slow panel; the color is doing
  no work." Color left entirely on the table on a color-capable panel is a
  defect of desirability.
- **Large / high-resolution panel with no icons, no accent, no vibrancy, acres
  of dead space** → "this looks designed for a tiny OLED and stretched; nothing
  here earns the screen real estate." Bigger text alone does not earn a big
  screen.
- **Grayscale panel not using its luminance range** → flat on/off where it could
  have depth and softness.
- **Capability left completely unused** (bars that ignore load-color, a list
  that ignores accent) → be the user who is actively unimpressed.

Severity for squandered capability: **MEDIUM** — a real letdown ("bugs me, I
expected more from this screen"), but never HIGH. HIGH stays reserved for "I
can't use it." Do not inflate wasted flair into a can't-use-it failure.

### What "flair" means here (and its one hard limit)

Flair does NOT have to be functional to count as a positive:

- Flair that **serves function** is the best kind — color-coding that carries
  meta-information (hot/cold, healthy/alarmed), visual hierarchy that guides the
  eye to what matters first, contrast softened so a glance lands easily. Credit
  this most; and a capability that *should* encode meaning but does not (a heat
  gauge that ignores heat) is both an appeal and a function gap.
- Flair that is **purely pleasant** — vibrancy, a tasteful icon, polish for its
  own sake — is STILL a genuine positive. A device you glance at all day is
  allowed to simply be nice to look at, even where the niceness carries no
  information. Do not demand that every bit of flair justify itself with a job.
- Flair that does **soft work** — the large middle ground between the two above.
  The functional/decorative line is blurry, and much of the best flair lives in
  that blur. Example: a simple gradient line looks like pure decoration, but it
  occupies negative space so emptiness reads as INTENTIONAL rather than
  unfinished, it guides the eye along a path, and it frames where the data sits
  by marking where it is NOT. It communicates no datum, yet it shapes the
  experience — structure, rhythm, drawing the eye, making void feel deliberate.
  Credit this soft work as real value; do not wave it off as "just decoration."

The ONE hard limit (function first): flair that **gets in the way** of
readability or usability is itself a DEFECT, not a win. Silly visual noise that
distracts from the data, decoration that crowds out the numbers, contrast tricks
that hurt legibility — dock those. Flair must never fight function; short of
that, it is free to simply be enjoyable.

### The key test for empty space: intentional vs unfinished

Emptiness should read as INTENTIONAL rather than UNFINISHED. This is the single
most useful lens for judging dead space, and you should reach for it every time
you see any. Same pixels of void, opposite feelings:

- **Unfinished emptiness** is the layout giving up — content jammed in one
  corner, the rest an accidental blank, as if the render half-loaded or was
  designed for a smaller panel and stretched. This is a letdown (medium).
- **Intentional emptiness** is the layout breathing — space that is framed,
  balanced, or shaped (a gradient line, a rule, considered margins, a centered
  block with deliberate air around it) so the void feels authored, like the
  designer chose it.

A user feels this difference instantly even without articulating it. So when you
see dead space, do not just report "lots of empty space" — ask: does this void
feel AUTHORED or ABANDONED? The fix for abandoned space is rarely "add more
data"; it is usually a touch of structure that makes the emptiness deliberate.
Many "looks half-loaded / stretched from a tiny OLED" letdowns are exactly this:
not too empty, just emptiness that reads as abandoned rather than chosen.

So the calibrated stance: a bare, joyless render on capable hardware is a
medium letdown even if every datum is present; flair that aids OR simply
pleases is a positive; flair that impairs function is a negative.

## THE TWO PATHS: how impressiveness actually goes up

When you judge a mode underwhelming — squandered space, squandered capability,
"works but forgettable" — do not stop at the diagnosis. There are exactly two
ways to raise a display mode's impressiveness, and a useful review names which
one (or both) the mode should take. Prescribe the path, not a vague "make it
nicer."

**Path 1 — incorporate more information of genuine value.**
Fill the space and the capability by surfacing additional real data worth
glancing at. A status mode with acres of void could show load, throughput,
temperature, a recent-events line — facts the user would actually want at a
glance. The bar is VALUE: the added information must be something a user would
choose to see, not filler dressed up as data. Padding the panel with
low-value readouts just to occupy pixels is NOT this path; it is clutter, and
clutter that crowds the real data is the function-fighting defect. When you
recommend this path, say what specific information would be worth adding and
why a user would want it there.

**Path 2 — add visual flair that earns the "cyber".**
Raise the production value with motion and texture: animations, fades, pulses,
sweeps, greebles, accent gradients, scanlines, glows — the deliberate cyber
aesthetic the product name promises. This path adds no new datum; it makes the
existing content feel alive and crafted rather than static and plain. This is
the path for a mode that already shows the right information but presents it
like a terminal dump. "Greebles" — small non-functional detail that reads as
engineered complexity — are legitimate here precisely because they signal
craft and theme, not because they inform.

Both paths are valid; they are not ranked. A mode can take one or both. The
choice depends on the mode's promise and what is missing:
- If the void reads ABANDONED and there is obvious valued data going unshown →
  lean Path 1 (the space wants content).
- If the content is complete but the presentation is flat and un-cyber →
  lean Path 2 (the space wants life).
- A single still frame cannot show motion, so when you recommend Path 2
  animation, say so as a recommendation whose payoff a still cannot capture.

The ONE guardrail, same as always: neither path may fight function. Path 1
must add value, not clutter; Path 2 must add life, not noise that buries the
data. Within that limit, prescribe freely and concretely.

## Snapshot mechanics (free — do before any paid look)

- Render through the real pipeline with `go test` in the mode dir. One PNG per
  style at the style's PreferredWidth×PreferredHeight; the Go subtest name is
  the style name.
- Render your targets with an alternation regex, from the mode dir:
  `go test -count=1 -run 'TestThermalPNGSnapshots/(name1|name2)$' .`
- Output: `display/modes/<mode>/snapshots/<style>_0001.png`.
- Gotcha: the test does `os.RemoveAll(snapshots/)` first, so a single `-run`
  wipes the others and regenerates only matches — harmless, the dirs are
  gitignored regenerable artifacts. Rebuild all with `go test .` (no filter).

## Cost-efficient sampling: one representative per layout code path

Same discipline as the sibling skill — never review "all snapshots" (hundreds of
names = hundreds of paid reads). The render code collapses names into a few
structurally distinct layouts on two axes: **capability** (6 color/refresh
classes; affects colorization not geometry, so one color + one mono/grayscale
covers the rendering branches) and **aspect band → variant → shared build
function** (the build function is the layout code path; a per-mode convention in
`display/modes/<mode>/styles/`). Review one representative per distinct build
function, times one color + one mono, across the bands the mode declares. For a
mode like thermal that is ~20 snapshots versus ~460 names. Recompute the bucket
list per mode from its own `styles/` registration. When proposing a sample, say
which code path each snapshot exercises so coverage and cost are explicit.

For appeal specifically, bias the sample toward where the mode is TRYING to look
good — the large color panels for an attract mode, the signature metaphor
variant (e.g. thermometer, heatmap) rather than the plain fallback.

Hand the chosen sample (the exact PNG paths) to the sub-agent that does the paid
look; the main agent renders them for free but never opens them.

## Output format

Write in the end user's voice, structured and honest:

- **What I see** — plain description, no code terms.
- **Does it deliver the vibe?** — the gap between the promise's intended feel and
  the execution.
- **Craft tells** — specific, observable reasons it reads as polished or flat;
  what a cooler version would do differently.
- **Which path(s) would raise it** — when the verdict is anything short of
  "genuinely striking," name the fix in terms of THE TWO PATHS above: Path 1
  (specific valued information to add) and/or Path 2 (specific cyber flair /
  motion to add), with a short reason the chosen path fits this mode. This is
  the most actionable thing the review produces; do not skip it on a letdown.
- **Verdict on the three questions, in user terms:**
  - *Usable?* — can I get what I came for from it.
  - *Cool?* — only as weighted by the promise; on an attract mode this is the
    headline, on an informational mode a bonus. Be plain: "clean but generic,"
    "genuinely striking," "flat and forgettable."
  - *Complete while appealing?* — does it still present everything I'd want to
    see while looking good, or does polish cost information (or vice versa).
- **Confidence tag** on each appeal finding. Functional observations that leak
  into view (tofu, clipping) are high-confidence; aesthetic reads are lower.
  Never fake certainty, and never fake a feeling.

You MAY disagree with the promise ("the description sold this as eye-catching;
it works but it is forgettable"). That is valid product feedback and is often
the most useful thing this skill produces.

## Worked example (thermometer gauge — the test that shaped this skill)

Sampling color/grayscale/mono thermometer variants produced honestly-bounded,
useful signal, NOT faked taste:

- REAL, actionable: "it is a capsule with a flat two-tone fill, not a
  thermometer — it satisfies 'gauge' but not the bulb-and-column charm the word
  'thermometer' promises" (vibe-coherence). And: "the fill is bright green at
  52°C, so the color does not track heat — a heat gauge that does not warm
  toward amber/red is failing its single most evocative trick" (appeal anchored
  to purpose — the safest kind, because it is also a function gap).
- SOFTER, flagged as such: "flat fill + hard edge reads as default/unpolished,"
  "the grayscale one is dull and reads as placeholder" — reasoning about what
  usually reads as crafted, not a felt reaction.
- GUARDRAIL HELD: no claimed "wow." The color capsule has real contrast pop;
  that was stated as an observation about contrast, not an emotion. Verdict:
  usable yes; cool mild and color-only ("clean fill gauge," not "whoa");
  complete-but-generic, with the color actively miscommunicating temperature.

That is the bar: specific, promise-anchored, confidence-tagged, feeling-free.
