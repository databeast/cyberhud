# MQTT

The mqtt display mode subscribes to a topic on an MQTT broker and renders each incoming message on the panel display. It supports plain and TLS connections, username and password login, optional JSON field extraction, and configurable line buffering for real-time message monitoring.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/mqtt/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 mqtt
cyberhudctl display mqtt broker=mqtt://localhost:1883 topic=sensors/#
```

## How It Works

The mqtt mode connects to the broker named by `broker` as an MQTT 5 client, subscribes to the `topic` filter and ingests each message's payload into a bounded ring buffer. Each payload is rendered as a text line on the panel, with the newest message at the bottom. The mode makes no connection until both a broker and a topic are set; until then the panel says which is missing. If the connection drops, the mode reconnects and subscribes again by itself.

The scheme of the broker URL selects the transport:

| Scheme | Transport |
|--------|-----------|
| `mqtt://` or `tcp://` | Plain TCP (default port 1883) |
| `mqtts://`, `ssl://` or `tls://` | TLS over TCP (default port 8883). The broker certificate is verified against the system's trusted roots. |
| `ws://` | MQTT over WebSocket |
| `wss://` | MQTT over secure WebSocket |

Credentials are not part of the URL. Set them with the `username` and `password` keys. The console shows a set password as `********`, but the saved policy file holds the password as typed.

The topic filter is the broker's own syntax: `+` matches one level and `#` matches the rest. A filter of `#` subscribes to every topic on the broker, so the feed shows the payload of every message from every topic. Pick a narrower filter if you want to tell sources apart.

When JSON field filtering is configured via `json_fields`, the mode parses each payload as a JSON object and shows only the specified fields as "key: value" lines. Payloads that are not valid JSON, or that lack the specified fields, are shown as they arrived. Changing `json_fields` takes effect on the next message without reconnecting.

The mode picks a visual style from your panel's resolution and capability class. Lines wider than the panel are clipped at the edge, and the panel shows the most recent messages that fit vertically.

## Options

--8<-- "_generated/options/mqtt.md"

## CLI Examples

Activate the mqtt mode on the main display region:

```sh
cyberhudctl display set 0 mqtt
```

Subscribe to every sensor topic on a local broker:

```sh
cyberhudctl display mqtt broker=mqtt://localhost:1883 topic=sensors/#
```

Connect over TLS with a login and show only two JSON fields:

```sh
cyberhudctl display mqtt broker=mqtts://broker.example.com:8883 username=hud password=secret topic=home/+/state json_fields=temperature,humidity
```

Increase the message buffer to retain more history:

```sh
cyberhudctl display mqtt max_lines=100
```

Query current mqtt mode settings:

```sh
cyberhudctl display mqtt
```

## Panel Compatibility

The mqtt mode is a text-rendering mode with no input controls required. It works across all panel capability classes, adapting its output to the available display surface.

| Capability | Description | Behavior |
|------------|-------------|----------|
| MonoFast | Monochrome OLED with fast refresh | Fully supported. Text rendered in native foreground color with automatic font sizing. |
| MonoSlow | Monochrome, slow refresh | Fully supported. Updates only on new messages to minimize redraws. |
| GrayscaleFast | Grayscale display with fast refresh | Fully supported. Text rendered in white/light gray with automatic layout. |
| GrayscaleSlow | Grayscale, slow refresh | Fully supported. Updates on new messages only. |
| ColorFast | Color TFT with fast refresh | Fully supported. Full-color text rendering with automatic layout. |
| ColorSlow | Color, slow refresh | Fully supported. Static rendering mode avoids unnecessary redraws between messages. |

No input controls are required. The mode has no minimum resolution requirement. Content is clipped and fitted to any panel size.

## Actions

The MQTT monitor advertises one action. Bind it to a panel input as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Clear | `clear` | Empty the message buffer |

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [ZMQ](zmq.md) — the same message feed for ZeroMQ streams
- [Ticker](ticker.md) — external data feed display with similar streaming text
- [Pager](pager.md) — file/pipe tailing mode with similar text rendering


<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
