<div class="hero" markdown>

<div markdown>

# CyberHUD Documentation

<p class="hero-lede" markdown>
Welcome to the documentation for **cyberhud**, a daemon that drives SPI and I2C displays on Raspberry Pi. It supports LCD, OLED, e-ink, and LED matrix panels with configurable display modes, GPIO monitoring, and systemd integration.
</p>

An easy no-code solution to all those PI Display HATs you have lying around, to finally build that mini-cyberdeck you keep thinking about.

Modern linux code, zero dependencies, two binary files.

</div>

![A 1.3 inch LCD HAT, the kind of panel cyberhud drives](display-modes/lcd_hat_flat_top_view.svg)

</div>

## Sections

<div class="grid cards" markdown>

- **[Getting Started](getting-started/index.md)**

    Setup, hardware identification, CLI usage, and troubleshooting.

- **[Configuration](configuration/index.md)**

    JSON config, schema reference, and systemd.

- **[Display Modes](display-modes/index.md)**

    All built-in display modes including informational dashboards, attract mode screensavers, and interactive menus.

- **[Reference](reference/index.md)**

    Architecture overview, component diagrams, and system design documentation.

</div>

CyberHUD includes 26 attract modes: ambient visual effects like bokeh, plasma, and starfield that you select (or rotate through with the cycle mode) to keep your panel visually engaged. Each mode's documentation page includes snapshot previews at representative resolutions.
