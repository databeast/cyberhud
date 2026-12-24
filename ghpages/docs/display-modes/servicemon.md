# Service Monitor

Which of the TCP and UDP ports you care about are bound on a network interface right now, and which process holds each one. You list the ports; the mode marks every one up in green or down in red. It answers "is the thing I run on this Pi actually listening?" at a glance.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/servicemon/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->

## Quick Start

```sh
cyberhudctl display set 0 servicemon
```

The default list watches `ssh` on TCP 22, and the web control UI on the port `cyberhudweb` is set to listen on whenever that is beyond loopback. To watch your own ports:

```sh
cyberhudctl display servicemon ports=ssh=tcp/22,http=tcp/80,dns=udp/53
```

## How It Works

The mode reads the machine's socket tables once every few seconds and checks each port on your list against them. A port is **up** when a socket of that protocol is bound to it on an address a network interface can reach: a specific interface address, or the wildcard `0.0.0.0` / `::`. A socket bound only to loopback (`127.0.0.1`, `::1`) cannot be reached from the network, so that port counts as **down**. Set `loopback_counts_as_up` to count it as up.

TCP counts only sockets in the listening state. UDP has no listening state, so a UDP socket that is bound and not connected counts as up.

Each port is one row: an LED, the port, and a name.

| Part | Shows |
|------|-------|
| LED | The state. On a color panel it is green when the port is up and red when it is down. On grayscale and 1-bit panels, where red and green cannot be told apart, it is a filled dot when up and a hollow ring when down. A lit LED glows, more brightly while its row flashes a change; 1-bit panels cannot draw a glow, so they show none. |
| Port | The port number and its protocol, such as `22/tcp`. `show_proto=false` leaves the protocol off. |
| Name | The label you gave the port, else the process holding it, such as `sshd`. Blank for a down port with no label. |

A panel that cannot hold every part drops them from the right: the name first, then the protocol. The LED and the port number are always shown. Text is never cut short, so a narrow panel shows fewer parts, not clipped ones. Every row is drawn in the same font: the largest, up to the region's normal size, in which the parts that fit show at least three ports (or all of them, when there are fewer). The list sits in the middle of the panel.

The text of a row follows its LED's color: green for a port that is up and red for one that is down, as gray levels on a grayscale panel. 1-bit panels draw the text white.

### The port list

`ports` is a comma-separated list. Each entry is an optional label, an equals sign, and the port as `protocol/number`:

| Entry | Means |
|-------|-------|
| `tcp/22` | TCP port 22. |
| `22` | The same: a bare number is TCP. |
| `udp/53` | UDP port 53. |
| `ssh=tcp/22` | TCP port 22, shown as `ssh` in place of the process name. |
| `tcp/cyberhudweb` | The port `cyberhudweb`, the web control UI, is set to listen on. Always listed. |
| `cyberhudweb=tcp/cyberhudweb-lan` | The same port, listed only while `cyberhudweb` is set to listen beyond loopback. This is the default entry. |

A label is up to 12 letters, digits and `_.-`. The list holds up to 64 ports and may not name one twice.

The words `cyberhudweb` and `cyberhudweb-lan` stand for the port in `CYBERHUDWEB_ADDR` in `/etc/default/cyberhudweb`, which `dpkg-reconfigure cyberhud` sets, or 8080 when the file does not say. The web UI binds `127.0.0.1` unless you chose otherwise, and a UI on loopback is not meant to be reached from the network, so a plain `cyberhudweb` entry would only read as down. `cyberhudweb-lan`, which the default list uses, leaves the entry off the panel while the address is loopback (`127.0.0.1`, `::1` or `localhost`) or the file is missing, and shows it once you set an address that reaches beyond the machine, such as `0.0.0.0:8080`. The monitor reads the file on every socket read, so the entry follows a change of address within a few seconds.

Ports are listed in numeric order, TCP before UDP on the same number. `sort=config` keeps the order you wrote them in, and `sort=down-first` puts the ports that are down at the top.

When there are more ports than the panel has rows, the list pages: each page stays up for `page_s` seconds, and the last row of a page shows the page counter, such as `2/3`, when the page has rows to spare. A port that changes state moves the list to the page it is on and holds it there for one page time. Slow panels never turn a page faster than every 30 seconds.

### Change of state

On a fast panel a port that goes up or down is announced: its row fades in, its name resolves out of scrambled glyphs, its LED glows in brighter green or red for a few seconds, and a scanline passes across the row. The `fade`, `decrypt`, `flash` and `sweep` options turn each effect off. Corner brackets frame the panel in the `color_accent` color; `brackets` turns them off. Ports already in their state when the mode starts settle in place with no effect. Slow panels draw none of the animation.

### Which process holds a port

Reading which process holds a socket means reading `/proc/<pid>/fd`, and the kernel shows that only for the account's own processes unless the account holds `CAP_SYS_PTRACE`. The packaged `cyberhudd.service` runs as the unprivileged `cyberhud` account, and the package does not grant it that capability unless you ask. Install asks whether to let the service monitor name the process holding each port (the default answer is no), and installs the capability as a systemd drop-in, `/etc/systemd/system/cyberhudd.service.d/50-cyberhud-ptrace.conf`, if you accept. `CAP_SYS_PTRACE` lets the daemon inspect and trace any process on the machine. Change the answer later with `sudo dpkg-reconfigure cyberhud`. If you run the daemon some other way, grant it there.

Without it the mode still works. A port that is up shows the account that owns it in parentheses, such as `(root)`, in place of the process name, and `?` when even that is unknown. A label replaces the name either way.

If the machine's socket tables cannot be read at all, for example on a system without `/proc/net`, the panel says "no socket data".

## Options

--8<-- "_generated/options/servicemon.md"

Configure options via the CLI:

```sh
cyberhudctl display servicemon <key>=<value>
```

## CLI Examples

Show the service monitor on the main region:

```sh
cyberhudctl display set 0 servicemon
```

Watch SSH, a web server, DNS and MQTT, with the DNS entry labelled:

```sh
cyberhudctl display servicemon ports=ssh=tcp/22,80,dns=udp/53,mqtt=tcp/1883
```

Put the ports that are down at the top:

```sh
cyberhudctl display servicemon sort=down-first
```

Count a port bound to loopback only as up:

```sh
cyberhudctl display servicemon loopback_counts_as_up=true
```

Read the sockets every 10 seconds and drop the animation:

```sh
cyberhudctl display servicemon poll_s=10 sweep=false flash=false
```

Query the current servicemon settings:

```sh
cyberhudctl display servicemon
```

## Panel Compatibility

Every supported panel resolution and capability has a servicemon style, and all of them draw the same list. The number of columns and the font follow the panel's width, and the number of rows per page follows its height. On a 32-pixel-wide portrait panel only the LED and the port number fit. Panels that do not refresh fast show the settled list, with no fades, scramble, flash or sweep, and the corner brackets stay still.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Users](users.md) — who is logged in to this machine
- [Border Frame](../configuration/border-frame.md) and [Wallpaper](../configuration/wallpaper.md) — decorations every mode supports
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
