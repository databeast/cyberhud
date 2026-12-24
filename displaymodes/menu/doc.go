// Package menu implements the menu display mode: the list of top-level
// screens a panel with input boots into. Structure follows the systemd mode,
// the canonical example of a cyberHUD display mode.
//
// # What the mode does
//
// The mode lists the modes its region can show (source.Entries): every mode
// in the catalog that the region allows, except the menu itself, labelled with
// the catalog title, in catalog priority order. The next and previous actions
// move the cursor, and the select action asks the runtime to switch the region
// to the chosen entry's mode.
//
// When the layout (modeapi.Env.Peers) has more than one region and more than
// one of them allows the chosen mode, select first swaps the list for the
// region choice (source.TargetEntries): those regions, then Back. Choosing
// another region asks the runtime to switch that one, through
// modeapi.TargetedSwitchRequester, and the menu returns to the mode list.
//
// The power sub-style lists the host power actions instead
// (source.PowerEntries): reboot, halt and power off. The services sub-style
// lists every loaded systemd service with its state (source.ServiceEntries,
// from host.Services), which a per-instance source.ServiceReader keeps current
// in the background; selecting one swaps the list for that unit's
// actions (source.UnitActionEntries): stop and restart when running, start
// otherwise, then Back. The resolved style's sub-style decides which list a frame
// draws (render.go). Power and service entries need a confirming second press
// within confirmWindow; the instance keeps the armed entry and the instant it
// armed, by the region clock. The next style action steps through the mode
// list, the power page and the services page, and back.
//
// # Package layout: who owns what
//
//   - source/ owns data. entries.go builds the entries from the catalog and the
//     region's allowed modes (modeapi.Env.Modes), data.go the MenuSnapshot
//     handed to every style, and policy.go the Policy (the sub-style choice).
//   - instance.go owns the mode lifecycle: the factory and catalog
//     registrations, and the per-region instance holding the cursor and the
//     first visible row, clamped to the rows the panel shows.
//   - actions.go owns input. Invoke moves the cursor, records the chosen
//     destination, which the input dispatcher collects through
//     modeapi.SwitchRequester, or arms and then runs a power action through
//     runtime/host.Power.
//   - policy.go declares the policy with policykit, which builds the console
//     command and policy persistence, so `display menu key=value` works and is
//     saved by `freeze policy`.
//   - render.go resolves the style for the panel and builds the view.
//   - registry.go lists every style. Registration order is the default and
//     the fitness tie-break, so keep it stable.
//   - styles/ owns placement only. A style receives the snapshot and decides
//     where rows go. It reads no policy and no clock.
//
// # Styles
//
// Each supported resolution has its own file, styles/styles_<W>x<H>.go,
// declaring a def and a build function for every capability at that size,
// once each for the mode list, the power sub-style and the services
// sub-style. All of them run
// the same base look, the entry list (styles/list.go), and let the renderer
// window it by cursor. styles/pattern.go shows how to
// change one panel alone.
package menu
