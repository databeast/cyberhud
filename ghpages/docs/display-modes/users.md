# Users

Who is logged in to this machine, in the compact form of the `w` command for small panels. A Pi is often headless, so the mode puts remote sessions first: who came in over the network, from where, how long they have been idle and how long they have been logged in.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/users/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->

## Quick Start

```sh
cyberhudctl display set 0 users
```

## How It Works

The mode lists the login sessions on the machine, oldest first, one row each: the user, where the session came from, how long its terminal has been idle, and how long the session has been logged in.

| Column | Shows |
|--------|-------|
| User | The account the session belongs to. |
| From | The host a remote session came from, such as `192.168.1.20`. A session at the machine's own console shows its terminal instead, such as `tty1`. |
| Idle | How long the session's terminal has gone unused, the idle time `w` reports: `<1m`, `42m`, `5h`, `3d`. `-` when the machine cannot tell. |
| Age | How long the session has been logged in, in the same units. |

A panel that cannot hold every column drops them from the right: Age first, then Idle, then From. The user is always shown. Text is never cut short, so a narrow panel shows fewer columns, not clipped ones. Every row is drawn in the same font: the largest, up to the region's normal size, in which the columns that fit show at least three sessions (or all of them, when there are fewer). The list sits in the middle of the panel.

Sessions at the machine's own console are drawn in gray on color and grayscale panels. 1-bit panels draw every row white; the From column still tells a console session (its terminal) from a remote one (its host).

When there are more sessions than the panel has rows, the list pages: each page stays up for `page_s` seconds, and the last row of a page shows the page counter, such as `2/3`, when the page has rows to spare. A login or logout moves the list to the page it happened on and holds it there for one page time, then the pages carry on from there. Slow panels never turn a page faster than every 30 seconds. With no sessions the panel says "no sessions", or "no session data" when the machine cannot list them.

### Login and logout

On a fast panel a login and a logout are announced:

- A new session fades in, its text resolving out of scrambled glyphs, and shows in green for a few seconds on color panels.
- An ended session stays on the list in red for about a second and a half while it fades out, and then the rows below it close up.

The `decrypt`, `fade` and `flash` options turn each effect off. Slow panels draw none of them: an ended session leaves the list at once.

### Where the sessions come from

The mode asks logind, the systemd login manager, over the system bus, which is what `loginctl list-sessions` reads. It runs no external program. logind tells the mode the moment a session starts or ends, so a login shows at once, and the mode reads again every 5 seconds so idle times stay current. Only people's sessions are listed: login greeters and lock screens are left out.

On a machine without logind the mode reads the utmp file instead and checks for changes every 2 seconds. utmp has no session ids of its own, so the terminal stands in for one.

Idle time is when the session's terminal was last read from, as `w` measures it. A session with no terminal has no idle time.

## Options

--8<-- "_generated/options/users.md"

Configure options via the CLI:

```sh
cyberhudctl display users <key>=<value>
```

## CLI Examples

Show the users mode on the main region:

```sh
cyberhudctl display set 0 users
```

Page every 10 seconds when the sessions do not all fit:

```sh
cyberhudctl display users page_s=10
```

Turn off the scramble when a session logs in:

```sh
cyberhudctl display users decrypt=false
```

Query the current users settings:

```sh
cyberhudctl display users
```

## Panel Compatibility

Every supported panel resolution and capability has a users style, and all of them draw the same list. The number of columns and the font follow the panel's width, and the number of rows per page follows its height. On a 32-pixel-wide portrait panel only the user column fits. Panels that do not refresh fast show the settled list, with no fades, no scramble and no color flash.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [System](system.md) — host, uptime and address information
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
