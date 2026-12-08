# Thermal

The thermal mode displays live temperature readings from the Linux kernel's thermal zone interface, rendering per-zone temperatures with history graphs, threshold-based color coding, and multiple visual styles. It provides dedicated thermal monitoring with configurable warning and critical thresholds, suitable for any panel size.

## Quick Start

```sh
cyberhudctl display set 0 thermal
```

## How It Works

The thermal mode reads temperature data from `/sys/class/thermal/thermal_zone*` directories at a configurable sampling interval (default: every 2 seconds). Each thermal zone provides a temperature value in millidegrees Celsius, which is converted to degrees Celsius for display.

The mode maintains a 64-sample sliding window of temperature history per zone, enabling sparkline graphs that show approximately 2 minutes of trend data at the default refresh rate. On each sample, the latest temperature is appended to the ring buffer, discarding the oldest entry when full.

Three severity levels drive color coding across all styles: normal (green), warning (yellow), and critical (red). Severity is determined by comparing the current temperature against the configured `warn_threshold` and `crit_threshold` values, with kernel-defined trip points factored in as a safety floor.

## Styles

Each style targets a specific panel form factor (resolution and display capability). The `style` option accepts registered per-resolution names, including:

- **color-fast-320x240-overview** — one row per zone with label, temperature, and progress bar. Targets ColorFast 320×240 landscape panels. Zones are ordered by zone ID ascending and truncated to the number of rows that fit. Zone labels render in the active foreground color while temperature values use severity colors.

- **color-fast-320x240-timegraph** — time-series graph with stacked sparklines showing temperature history for all zones. Targets ColorFast 320×240 landscape panels. Each zone's sparkline is colored by that zone's severity level.

- **color-fast-240x320-thermometer** — vertical thermometer bar display showing zone temperatures as filled vertical bars. Targets ColorFast 240×320 portrait panels. Bar fill height and color reflect severity level.

- **color-fast-240x320-spark** — sparkline-focused portrait layout with compact per-zone history graphs. Targets ColorFast 240×320 portrait panels. Optimized for trend visualization on narrow side-mounted displays.

- **color-fast-240x320-heatmap** — heatmap-style visualization mapping zone temperatures to a color grid. Targets ColorFast 240×320 portrait panels. Provides an at-a-glance thermal overview using heat-mapped cells.

- **color-fast-240x320-leds** — LED-style zone indicators with circular status lights per zone. Targets ColorFast 240×320 portrait panels. Each LED is colored by severity, ideal for quick status checks.

- **color-fast-240x320-avg-thermo** — average thermometer display showing the mean temperature across all zones as a single vertical bar. Targets ColorFast 240×320 portrait panels.

- **mono-slow-128x64-compact** — compact monochrome layout for small OLEDs: the hottest zone, its history sparkline and range, then secondary zones. Targets MonoSlow 128×64 panels. High-contrast text rendering with zone labels and temperatures.

- **mono-fast-128x128-detail** — detailed monochrome layout with more vertical space for additional zone rows. Targets MonoFast 128×128 panels.

- **grayscale-slow-296x128-overview** — overview layout for slow panels. Targets GrayscaleSlow 296×128 panels. Static temperature frame that updates at the configured refresh interval.

- **grayscale-fast-400x300-overview** — overview layout for grayscale displays with room for multiple zones and history. Targets GrayscaleFast 400×300 panels.

When no explicit style is configured, the daemon first uses the panel's thermal style alias if one is registered. Otherwise, it selects the best style using fitness scoring. Each registered style declares the resolution and capability it supports; the style with the highest fitness score for the current panel is selected, with registration-order tie-breaking (first registered wins).

Each style automatically selects the best bitmap font for the available panel space.

<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/color-fast-800x480-detail_0001.png" alt="color-fast-800x480-detail 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-800x480-graph_0001.png" alt="color-fast-800x480-graph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-800x480-minimal_0001.png" alt="color-fast-800x480-minimal 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-800x480-overview_0001.png" alt="color-fast-800x480-overview 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-800x480-timegraph_0001.png" alt="color-fast-800x480-timegraph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-avg-thermo_0001.png" alt="color-fast-480x800-avg-thermo 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-heatmap_0001.png" alt="color-fast-480x800-heatmap 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-leds_0001.png" alt="color-fast-480x800-leds 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-minimal_0001.png" alt="color-fast-480x800-minimal 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-spark_0001.png" alt="color-fast-480x800-spark 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800-thermometer_0001.png" alt="color-fast-480x800-thermometer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320-detail_0001.png" alt="color-fast-480x320-detail 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320-graph_0001.png" alt="color-fast-480x320-graph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320-minimal_0001.png" alt="color-fast-480x320-minimal 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320-overview_0001.png" alt="color-fast-480x320-overview 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320-timegraph_0001.png" alt="color-fast-480x320-timegraph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-avg-thermo_0001.png" alt="color-fast-320x480-avg-thermo 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-heatmap_0001.png" alt="color-fast-320x480-heatmap 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-leds_0001.png" alt="color-fast-320x480-leds 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-minimal_0001.png" alt="color-fast-320x480-minimal 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-spark_0001.png" alt="color-fast-320x480-spark 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480-thermometer_0001.png" alt="color-fast-320x480-thermometer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240-detail_0001.png" alt="color-fast-320x240-detail 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240-graph_0001.png" alt="color-fast-320x240-graph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240-minimal_0001.png" alt="color-fast-320x240-minimal 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240-overview_0001.png" alt="color-fast-320x240-overview 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240-timegraph_0001.png" alt="color-fast-320x240-timegraph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-avg-thermo_0001.png" alt="color-fast-240x320-avg-thermo 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-heatmap_0001.png" alt="color-fast-240x320-heatmap 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-leds_0001.png" alt="color-fast-240x320-leds 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-minimal_0001.png" alt="color-fast-240x320-minimal 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-spark_0001.png" alt="color-fast-240x320-spark 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320-thermometer_0001.png" alt="color-fast-240x320-thermometer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240-detail_0001.png" alt="color-fast-240x240-detail 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240-graph_0001.png" alt="color-fast-240x240-graph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240-minimal_0001.png" alt="color-fast-240x240-minimal 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240-overview_0001.png" alt="color-fast-240x240-overview 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240-timegraph_0001.png" alt="color-fast-240x240-timegraph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135-detail_0001.png" alt="color-fast-240x135-detail 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135-graph_0001.png" alt="color-fast-240x135-graph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135-minimal_0001.png" alt="color-fast-240x135-minimal 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135-overview_0001.png" alt="color-fast-240x135-overview 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135-timegraph_0001.png" alt="color-fast-240x135-timegraph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-avg-thermo_0001.png" alt="color-fast-135x240-avg-thermo 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-heatmap_0001.png" alt="color-fast-135x240-heatmap 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-leds_0001.png" alt="color-fast-135x240-leds 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-minimal_0001.png" alt="color-fast-135x240-minimal 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-spark_0001.png" alt="color-fast-135x240-spark 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240-thermometer_0001.png" alt="color-fast-135x240-thermometer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128-detail_0001.png" alt="color-fast-160x128-detail 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128-graph_0001.png" alt="color-fast-160x128-graph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128-minimal_0001.png" alt="color-fast-160x128-minimal 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128-overview_0001.png" alt="color-fast-160x128-overview 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128-timegraph_0001.png" alt="color-fast-160x128-timegraph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-avg-thermo_0001.png" alt="color-fast-128x160-avg-thermo 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-heatmap_0001.png" alt="color-fast-128x160-heatmap 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-leds_0001.png" alt="color-fast-128x160-leds 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-minimal_0001.png" alt="color-fast-128x160-minimal 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-spark_0001.png" alt="color-fast-128x160-spark 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160-thermometer_0001.png" alt="color-fast-128x160-thermometer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128-detail_0001.png" alt="color-fast-128x128-detail 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128-graph_0001.png" alt="color-fast-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128-minimal_0001.png" alt="color-fast-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128-overview_0001.png" alt="color-fast-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128-timegraph_0001.png" alt="color-fast-128x128-timegraph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80-detail_0001.png" alt="color-fast-160x80-detail 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80-graph_0001.png" alt="color-fast-160x80-graph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80-minimal_0001.png" alt="color-fast-160x80-minimal 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80-overview_0001.png" alt="color-fast-160x80-overview 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80-timegraph_0001.png" alt="color-fast-160x80-timegraph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-avg-thermo_0001.png" alt="color-fast-80x160-avg-thermo 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-heatmap_0001.png" alt="color-fast-80x160-heatmap 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-leds_0001.png" alt="color-fast-80x160-leds 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-minimal_0001.png" alt="color-fast-80x160-minimal 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-spark_0001.png" alt="color-fast-80x160-spark 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160-thermometer_0001.png" alt="color-fast-80x160-thermometer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/color-slow-800x480-detail_0001.png" alt="color-slow-800x480-detail 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-800x480-graph_0001.png" alt="color-slow-800x480-graph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-800x480-minimal_0001.png" alt="color-slow-800x480-minimal 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-800x480-overview_0001.png" alt="color-slow-800x480-overview 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-avg-thermo_0001.png" alt="color-slow-480x800-avg-thermo 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-heatmap_0001.png" alt="color-slow-480x800-heatmap 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-leds_0001.png" alt="color-slow-480x800-leds 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-minimal_0001.png" alt="color-slow-480x800-minimal 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-spark_0001.png" alt="color-slow-480x800-spark 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800-thermometer_0001.png" alt="color-slow-480x800-thermometer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x320-detail_0001.png" alt="color-slow-480x320-detail 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x320-graph_0001.png" alt="color-slow-480x320-graph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x320-minimal_0001.png" alt="color-slow-480x320-minimal 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x320-overview_0001.png" alt="color-slow-480x320-overview 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-avg-thermo_0001.png" alt="color-slow-320x480-avg-thermo 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-heatmap_0001.png" alt="color-slow-320x480-heatmap 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-leds_0001.png" alt="color-slow-320x480-leds 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-minimal_0001.png" alt="color-slow-320x480-minimal 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-spark_0001.png" alt="color-slow-320x480-spark 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480-thermometer_0001.png" alt="color-slow-320x480-thermometer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-400x300-detail_0001.png" alt="color-slow-400x300-detail 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-400x300-graph_0001.png" alt="color-slow-400x300-graph 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-400x300-minimal_0001.png" alt="color-slow-400x300-minimal 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-400x300-overview_0001.png" alt="color-slow-400x300-overview 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-avg-thermo_0001.png" alt="color-slow-300x400-avg-thermo 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-heatmap_0001.png" alt="color-slow-300x400-heatmap 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-leds_0001.png" alt="color-slow-300x400-leds 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-minimal_0001.png" alt="color-slow-300x400-minimal 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-spark_0001.png" alt="color-slow-300x400-spark 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400-thermometer_0001.png" alt="color-slow-300x400-thermometer 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x240-detail_0001.png" alt="color-slow-320x240-detail 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x240-graph_0001.png" alt="color-slow-320x240-graph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x240-minimal_0001.png" alt="color-slow-320x240-minimal 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x240-overview_0001.png" alt="color-slow-320x240-overview 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-avg-thermo_0001.png" alt="color-slow-240x320-avg-thermo 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-heatmap_0001.png" alt="color-slow-240x320-heatmap 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-leds_0001.png" alt="color-slow-240x320-leds 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-minimal_0001.png" alt="color-slow-240x320-minimal 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-spark_0001.png" alt="color-slow-240x320-spark 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320-thermometer_0001.png" alt="color-slow-240x320-thermometer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x240-detail_0001.png" alt="color-slow-240x240-detail 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x240-graph_0001.png" alt="color-slow-240x240-graph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x240-minimal_0001.png" alt="color-slow-240x240-minimal 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x240-overview_0001.png" alt="color-slow-240x240-overview 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-264x176-detail_0001.png" alt="color-slow-264x176-detail 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-264x176-graph_0001.png" alt="color-slow-264x176-graph 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-264x176-minimal_0001.png" alt="color-slow-264x176-minimal 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-264x176-overview_0001.png" alt="color-slow-264x176-overview 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-avg-thermo_0001.png" alt="color-slow-176x264-avg-thermo 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-heatmap_0001.png" alt="color-slow-176x264-heatmap 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-leds_0001.png" alt="color-slow-176x264-leds 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-minimal_0001.png" alt="color-slow-176x264-minimal 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-spark_0001.png" alt="color-slow-176x264-spark 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264-thermometer_0001.png" alt="color-slow-176x264-thermometer 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-200x200-detail_0001.png" alt="color-slow-200x200-detail 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-200x200-graph_0001.png" alt="color-slow-200x200-graph 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-200x200-minimal_0001.png" alt="color-slow-200x200-minimal 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-200x200-overview_0001.png" alt="color-slow-200x200-overview 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-296x128-detail_0001.png" alt="color-slow-296x128-detail 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-296x128-graph_0001.png" alt="color-slow-296x128-graph 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-296x128-minimal_0001.png" alt="color-slow-296x128-minimal 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-296x128-overview_0001.png" alt="color-slow-296x128-overview 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-avg-thermo_0001.png" alt="color-slow-128x296-avg-thermo 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-heatmap_0001.png" alt="color-slow-128x296-heatmap 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-leds_0001.png" alt="color-slow-128x296-leds 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-minimal_0001.png" alt="color-slow-128x296-minimal 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-spark_0001.png" alt="color-slow-128x296-spark 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296-thermometer_0001.png" alt="color-slow-128x296-thermometer 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x135-detail_0001.png" alt="color-slow-240x135-detail 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x135-graph_0001.png" alt="color-slow-240x135-graph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x135-minimal_0001.png" alt="color-slow-240x135-minimal 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x135-overview_0001.png" alt="color-slow-240x135-overview 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-avg-thermo_0001.png" alt="color-slow-135x240-avg-thermo 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-heatmap_0001.png" alt="color-slow-135x240-heatmap 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-leds_0001.png" alt="color-slow-135x240-leds 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-minimal_0001.png" alt="color-slow-135x240-minimal 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-spark_0001.png" alt="color-slow-135x240-spark 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240-thermometer_0001.png" alt="color-slow-135x240-thermometer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-250x122-detail_0001.png" alt="color-slow-250x122-detail 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-250x122-graph_0001.png" alt="color-slow-250x122-graph 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-250x122-minimal_0001.png" alt="color-slow-250x122-minimal 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-250x122-overview_0001.png" alt="color-slow-250x122-overview 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-avg-thermo_0001.png" alt="color-slow-122x250-avg-thermo 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-heatmap_0001.png" alt="color-slow-122x250-heatmap 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-leds_0001.png" alt="color-slow-122x250-leds 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-minimal_0001.png" alt="color-slow-122x250-minimal 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-spark_0001.png" alt="color-slow-122x250-spark 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250-thermometer_0001.png" alt="color-slow-122x250-thermometer 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-212x104-detail_0001.png" alt="color-slow-212x104-detail 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-212x104-graph_0001.png" alt="color-slow-212x104-graph 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-212x104-minimal_0001.png" alt="color-slow-212x104-minimal 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-212x104-overview_0001.png" alt="color-slow-212x104-overview 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-avg-thermo_0001.png" alt="color-slow-104x212-avg-thermo 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-heatmap_0001.png" alt="color-slow-104x212-heatmap 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-leds_0001.png" alt="color-slow-104x212-leds 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-minimal_0001.png" alt="color-slow-104x212-minimal 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-spark_0001.png" alt="color-slow-104x212-spark 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212-thermometer_0001.png" alt="color-slow-104x212-thermometer 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x128-detail_0001.png" alt="color-slow-160x128-detail 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x128-graph_0001.png" alt="color-slow-160x128-graph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x128-minimal_0001.png" alt="color-slow-160x128-minimal 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x128-overview_0001.png" alt="color-slow-160x128-overview 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-avg-thermo_0001.png" alt="color-slow-128x160-avg-thermo 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-heatmap_0001.png" alt="color-slow-128x160-heatmap 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-leds_0001.png" alt="color-slow-128x160-leds 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-minimal_0001.png" alt="color-slow-128x160-minimal 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-spark_0001.png" alt="color-slow-128x160-spark 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160-thermometer_0001.png" alt="color-slow-128x160-thermometer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x128-detail_0001.png" alt="color-slow-128x128-detail 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x128-graph_0001.png" alt="color-slow-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x128-minimal_0001.png" alt="color-slow-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x128-overview_0001.png" alt="color-slow-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x80-detail_0001.png" alt="color-slow-160x80-detail 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x80-graph_0001.png" alt="color-slow-160x80-graph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x80-minimal_0001.png" alt="color-slow-160x80-minimal 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x80-overview_0001.png" alt="color-slow-160x80-overview 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-avg-thermo_0001.png" alt="color-slow-80x160-avg-thermo 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-heatmap_0001.png" alt="color-slow-80x160-heatmap 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-leds_0001.png" alt="color-slow-80x160-leds 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-minimal_0001.png" alt="color-slow-80x160-minimal 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-spark_0001.png" alt="color-slow-80x160-spark 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160-thermometer_0001.png" alt="color-slow-80x160-thermometer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x64-detail_0001.png" alt="color-slow-128x64-detail 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x64-graph_0001.png" alt="color-slow-128x64-graph 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x64-minimal_0001.png" alt="color-slow-128x64-minimal 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x64-overview_0001.png" alt="color-slow-128x64-overview 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-avg-thermo_0001.png" alt="color-slow-64x128-avg-thermo 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-heatmap_0001.png" alt="color-slow-64x128-heatmap 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-leds_0001.png" alt="color-slow-64x128-leds 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-minimal_0001.png" alt="color-slow-64x128-minimal 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-spark_0001.png" alt="color-slow-64x128-spark 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128-thermometer_0001.png" alt="color-slow-64x128-thermometer 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x32-minimal_0001.png" alt="color-slow-128x32-minimal 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-32x128-minimal_0001.png" alt="color-slow-32x128-minimal 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480-detail_0001.png" alt="grayscale-fast-800x480-detail 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480-graph_0001.png" alt="grayscale-fast-800x480-graph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480-minimal_0001.png" alt="grayscale-fast-800x480-minimal 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480-overview_0001.png" alt="grayscale-fast-800x480-overview 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480-timegraph_0001.png" alt="grayscale-fast-800x480-timegraph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-avg-thermo_0001.png" alt="grayscale-fast-480x800-avg-thermo 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-heatmap_0001.png" alt="grayscale-fast-480x800-heatmap 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-leds_0001.png" alt="grayscale-fast-480x800-leds 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-minimal_0001.png" alt="grayscale-fast-480x800-minimal 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-spark_0001.png" alt="grayscale-fast-480x800-spark 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800-thermometer_0001.png" alt="grayscale-fast-480x800-thermometer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320-detail_0001.png" alt="grayscale-fast-480x320-detail 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320-graph_0001.png" alt="grayscale-fast-480x320-graph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320-minimal_0001.png" alt="grayscale-fast-480x320-minimal 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320-overview_0001.png" alt="grayscale-fast-480x320-overview 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320-timegraph_0001.png" alt="grayscale-fast-480x320-timegraph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-avg-thermo_0001.png" alt="grayscale-fast-320x480-avg-thermo 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-heatmap_0001.png" alt="grayscale-fast-320x480-heatmap 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-leds_0001.png" alt="grayscale-fast-320x480-leds 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-minimal_0001.png" alt="grayscale-fast-320x480-minimal 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-spark_0001.png" alt="grayscale-fast-320x480-spark 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480-thermometer_0001.png" alt="grayscale-fast-320x480-thermometer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-400x300-detail_0001.png" alt="grayscale-fast-400x300-detail 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-400x300-graph_0001.png" alt="grayscale-fast-400x300-graph 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-400x300-minimal_0001.png" alt="grayscale-fast-400x300-minimal 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-400x300-timegraph_0001.png" alt="grayscale-fast-400x300-timegraph 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-400x300_0001.png" alt="grayscale-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240-detail_0001.png" alt="grayscale-fast-320x240-detail 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240-graph_0001.png" alt="grayscale-fast-320x240-graph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240-minimal_0001.png" alt="grayscale-fast-320x240-minimal 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240-overview_0001.png" alt="grayscale-fast-320x240-overview 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240-timegraph_0001.png" alt="grayscale-fast-320x240-timegraph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-avg-thermo_0001.png" alt="grayscale-fast-240x320-avg-thermo 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-heatmap_0001.png" alt="grayscale-fast-240x320-heatmap 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-leds_0001.png" alt="grayscale-fast-240x320-leds 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-minimal_0001.png" alt="grayscale-fast-240x320-minimal 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-spark_0001.png" alt="grayscale-fast-240x320-spark 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320-thermometer_0001.png" alt="grayscale-fast-240x320-thermometer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240-detail_0001.png" alt="grayscale-fast-240x240-detail 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240-graph_0001.png" alt="grayscale-fast-240x240-graph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240-minimal_0001.png" alt="grayscale-fast-240x240-minimal 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240-overview_0001.png" alt="grayscale-fast-240x240-overview 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240-timegraph_0001.png" alt="grayscale-fast-240x240-timegraph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135-detail_0001.png" alt="grayscale-fast-240x135-detail 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135-graph_0001.png" alt="grayscale-fast-240x135-graph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135-minimal_0001.png" alt="grayscale-fast-240x135-minimal 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135-overview_0001.png" alt="grayscale-fast-240x135-overview 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135-timegraph_0001.png" alt="grayscale-fast-240x135-timegraph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-avg-thermo_0001.png" alt="grayscale-fast-135x240-avg-thermo 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-heatmap_0001.png" alt="grayscale-fast-135x240-heatmap 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-leds_0001.png" alt="grayscale-fast-135x240-leds 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-minimal_0001.png" alt="grayscale-fast-135x240-minimal 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-spark_0001.png" alt="grayscale-fast-135x240-spark 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240-thermometer_0001.png" alt="grayscale-fast-135x240-thermometer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128-detail_0001.png" alt="grayscale-fast-160x128-detail 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128-graph_0001.png" alt="grayscale-fast-160x128-graph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128-minimal_0001.png" alt="grayscale-fast-160x128-minimal 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128-overview_0001.png" alt="grayscale-fast-160x128-overview 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128-timegraph_0001.png" alt="grayscale-fast-160x128-timegraph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-avg-thermo_0001.png" alt="grayscale-fast-128x160-avg-thermo 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-heatmap_0001.png" alt="grayscale-fast-128x160-heatmap 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-leds_0001.png" alt="grayscale-fast-128x160-leds 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-minimal_0001.png" alt="grayscale-fast-128x160-minimal 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-spark_0001.png" alt="grayscale-fast-128x160-spark 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160-thermometer_0001.png" alt="grayscale-fast-128x160-thermometer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128-detail_0001.png" alt="grayscale-fast-128x128-detail 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128-graph_0001.png" alt="grayscale-fast-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128-minimal_0001.png" alt="grayscale-fast-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128-overview_0001.png" alt="grayscale-fast-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128-timegraph_0001.png" alt="grayscale-fast-128x128-timegraph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80-detail_0001.png" alt="grayscale-fast-160x80-detail 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80-graph_0001.png" alt="grayscale-fast-160x80-graph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80-minimal_0001.png" alt="grayscale-fast-160x80-minimal 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80-overview_0001.png" alt="grayscale-fast-160x80-overview 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80-timegraph_0001.png" alt="grayscale-fast-160x80-timegraph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-avg-thermo_0001.png" alt="grayscale-fast-80x160-avg-thermo 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-heatmap_0001.png" alt="grayscale-fast-80x160-heatmap 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-leds_0001.png" alt="grayscale-fast-80x160-leds 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-minimal_0001.png" alt="grayscale-fast-80x160-minimal 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-spark_0001.png" alt="grayscale-fast-80x160-spark 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160-thermometer_0001.png" alt="grayscale-fast-80x160-thermometer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/grayscale-slow-800x480-detail_0001.png" alt="grayscale-slow-800x480-detail 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-800x480-graph_0001.png" alt="grayscale-slow-800x480-graph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-800x480-minimal_0001.png" alt="grayscale-slow-800x480-minimal 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-800x480-overview_0001.png" alt="grayscale-slow-800x480-overview 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-avg-thermo_0001.png" alt="grayscale-slow-480x800-avg-thermo 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-heatmap_0001.png" alt="grayscale-slow-480x800-heatmap 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-leds_0001.png" alt="grayscale-slow-480x800-leds 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-minimal_0001.png" alt="grayscale-slow-480x800-minimal 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-spark_0001.png" alt="grayscale-slow-480x800-spark 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800-thermometer_0001.png" alt="grayscale-slow-480x800-thermometer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x320-detail_0001.png" alt="grayscale-slow-480x320-detail 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x320-graph_0001.png" alt="grayscale-slow-480x320-graph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x320-minimal_0001.png" alt="grayscale-slow-480x320-minimal 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x320-overview_0001.png" alt="grayscale-slow-480x320-overview 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-avg-thermo_0001.png" alt="grayscale-slow-320x480-avg-thermo 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-heatmap_0001.png" alt="grayscale-slow-320x480-heatmap 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-leds_0001.png" alt="grayscale-slow-320x480-leds 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-minimal_0001.png" alt="grayscale-slow-320x480-minimal 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-spark_0001.png" alt="grayscale-slow-320x480-spark 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480-thermometer_0001.png" alt="grayscale-slow-320x480-thermometer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-400x300-detail_0001.png" alt="grayscale-slow-400x300-detail 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-400x300-graph_0001.png" alt="grayscale-slow-400x300-graph 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-400x300-minimal_0001.png" alt="grayscale-slow-400x300-minimal 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-400x300-overview_0001.png" alt="grayscale-slow-400x300-overview 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-avg-thermo_0001.png" alt="grayscale-slow-300x400-avg-thermo 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-heatmap_0001.png" alt="grayscale-slow-300x400-heatmap 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-leds_0001.png" alt="grayscale-slow-300x400-leds 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-minimal_0001.png" alt="grayscale-slow-300x400-minimal 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-spark_0001.png" alt="grayscale-slow-300x400-spark 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400-thermometer_0001.png" alt="grayscale-slow-300x400-thermometer 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x240-detail_0001.png" alt="grayscale-slow-320x240-detail 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x240-graph_0001.png" alt="grayscale-slow-320x240-graph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x240-minimal_0001.png" alt="grayscale-slow-320x240-minimal 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x240-overview_0001.png" alt="grayscale-slow-320x240-overview 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-avg-thermo_0001.png" alt="grayscale-slow-240x320-avg-thermo 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-heatmap_0001.png" alt="grayscale-slow-240x320-heatmap 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-leds_0001.png" alt="grayscale-slow-240x320-leds 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-minimal_0001.png" alt="grayscale-slow-240x320-minimal 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-spark_0001.png" alt="grayscale-slow-240x320-spark 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320-thermometer_0001.png" alt="grayscale-slow-240x320-thermometer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x240-detail_0001.png" alt="grayscale-slow-240x240-detail 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x240-graph_0001.png" alt="grayscale-slow-240x240-graph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x240-minimal_0001.png" alt="grayscale-slow-240x240-minimal 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x240-overview_0001.png" alt="grayscale-slow-240x240-overview 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-264x176-detail_0001.png" alt="grayscale-slow-264x176-detail 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-264x176-graph_0001.png" alt="grayscale-slow-264x176-graph 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-264x176-minimal_0001.png" alt="grayscale-slow-264x176-minimal 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-264x176-overview_0001.png" alt="grayscale-slow-264x176-overview 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-avg-thermo_0001.png" alt="grayscale-slow-176x264-avg-thermo 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-heatmap_0001.png" alt="grayscale-slow-176x264-heatmap 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-leds_0001.png" alt="grayscale-slow-176x264-leds 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-minimal_0001.png" alt="grayscale-slow-176x264-minimal 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-spark_0001.png" alt="grayscale-slow-176x264-spark 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264-thermometer_0001.png" alt="grayscale-slow-176x264-thermometer 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-200x200-detail_0001.png" alt="grayscale-slow-200x200-detail 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-200x200-graph_0001.png" alt="grayscale-slow-200x200-graph 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-200x200-minimal_0001.png" alt="grayscale-slow-200x200-minimal 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-200x200-overview_0001.png" alt="grayscale-slow-200x200-overview 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-296x128-detail_0001.png" alt="grayscale-slow-296x128-detail 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-296x128-graph_0001.png" alt="grayscale-slow-296x128-graph 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-296x128-minimal_0001.png" alt="grayscale-slow-296x128-minimal 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-avg-thermo_0001.png" alt="grayscale-slow-128x296-avg-thermo 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-heatmap_0001.png" alt="grayscale-slow-128x296-heatmap 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-leds_0001.png" alt="grayscale-slow-128x296-leds 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-minimal_0001.png" alt="grayscale-slow-128x296-minimal 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-spark_0001.png" alt="grayscale-slow-128x296-spark 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296-thermometer_0001.png" alt="grayscale-slow-128x296-thermometer 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x135-detail_0001.png" alt="grayscale-slow-240x135-detail 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x135-graph_0001.png" alt="grayscale-slow-240x135-graph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x135-minimal_0001.png" alt="grayscale-slow-240x135-minimal 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x135-overview_0001.png" alt="grayscale-slow-240x135-overview 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-avg-thermo_0001.png" alt="grayscale-slow-135x240-avg-thermo 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-heatmap_0001.png" alt="grayscale-slow-135x240-heatmap 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-leds_0001.png" alt="grayscale-slow-135x240-leds 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-minimal_0001.png" alt="grayscale-slow-135x240-minimal 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-spark_0001.png" alt="grayscale-slow-135x240-spark 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240-thermometer_0001.png" alt="grayscale-slow-135x240-thermometer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-250x122-detail_0001.png" alt="grayscale-slow-250x122-detail 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-250x122-graph_0001.png" alt="grayscale-slow-250x122-graph 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-250x122-minimal_0001.png" alt="grayscale-slow-250x122-minimal 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-250x122-overview_0001.png" alt="grayscale-slow-250x122-overview 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-avg-thermo_0001.png" alt="grayscale-slow-122x250-avg-thermo 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-heatmap_0001.png" alt="grayscale-slow-122x250-heatmap 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-leds_0001.png" alt="grayscale-slow-122x250-leds 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-minimal_0001.png" alt="grayscale-slow-122x250-minimal 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-spark_0001.png" alt="grayscale-slow-122x250-spark 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250-thermometer_0001.png" alt="grayscale-slow-122x250-thermometer 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-212x104-detail_0001.png" alt="grayscale-slow-212x104-detail 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-212x104-graph_0001.png" alt="grayscale-slow-212x104-graph 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-212x104-minimal_0001.png" alt="grayscale-slow-212x104-minimal 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-212x104-overview_0001.png" alt="grayscale-slow-212x104-overview 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-avg-thermo_0001.png" alt="grayscale-slow-104x212-avg-thermo 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-heatmap_0001.png" alt="grayscale-slow-104x212-heatmap 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-leds_0001.png" alt="grayscale-slow-104x212-leds 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-minimal_0001.png" alt="grayscale-slow-104x212-minimal 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-spark_0001.png" alt="grayscale-slow-104x212-spark 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212-thermometer_0001.png" alt="grayscale-slow-104x212-thermometer 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x128-detail_0001.png" alt="grayscale-slow-160x128-detail 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x128-graph_0001.png" alt="grayscale-slow-160x128-graph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x128-minimal_0001.png" alt="grayscale-slow-160x128-minimal 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x128-overview_0001.png" alt="grayscale-slow-160x128-overview 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-avg-thermo_0001.png" alt="grayscale-slow-128x160-avg-thermo 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-heatmap_0001.png" alt="grayscale-slow-128x160-heatmap 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-leds_0001.png" alt="grayscale-slow-128x160-leds 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-minimal_0001.png" alt="grayscale-slow-128x160-minimal 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-spark_0001.png" alt="grayscale-slow-128x160-spark 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160-thermometer_0001.png" alt="grayscale-slow-128x160-thermometer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x128-detail_0001.png" alt="grayscale-slow-128x128-detail 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x128-graph_0001.png" alt="grayscale-slow-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x128-minimal_0001.png" alt="grayscale-slow-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x128-overview_0001.png" alt="grayscale-slow-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x80-detail_0001.png" alt="grayscale-slow-160x80-detail 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x80-graph_0001.png" alt="grayscale-slow-160x80-graph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x80-minimal_0001.png" alt="grayscale-slow-160x80-minimal 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x80-overview_0001.png" alt="grayscale-slow-160x80-overview 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-avg-thermo_0001.png" alt="grayscale-slow-80x160-avg-thermo 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-heatmap_0001.png" alt="grayscale-slow-80x160-heatmap 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-leds_0001.png" alt="grayscale-slow-80x160-leds 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-minimal_0001.png" alt="grayscale-slow-80x160-minimal 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-spark_0001.png" alt="grayscale-slow-80x160-spark 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160-thermometer_0001.png" alt="grayscale-slow-80x160-thermometer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x64-detail_0001.png" alt="grayscale-slow-128x64-detail 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x64-graph_0001.png" alt="grayscale-slow-128x64-graph 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x64-minimal_0001.png" alt="grayscale-slow-128x64-minimal 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x64-overview_0001.png" alt="grayscale-slow-128x64-overview 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-avg-thermo_0001.png" alt="grayscale-slow-64x128-avg-thermo 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-heatmap_0001.png" alt="grayscale-slow-64x128-heatmap 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-leds_0001.png" alt="grayscale-slow-64x128-leds 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-minimal_0001.png" alt="grayscale-slow-64x128-minimal 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-spark_0001.png" alt="grayscale-slow-64x128-spark 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128-thermometer_0001.png" alt="grayscale-slow-64x128-thermometer 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x32-minimal_0001.png" alt="grayscale-slow-128x32-minimal 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-32x128-minimal_0001.png" alt="grayscale-slow-32x128-minimal 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/mono-fast-128x128-graph_0001.png" alt="mono-fast-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x128-minimal_0001.png" alt="mono-fast-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x128-overview_0001.png" alt="mono-fast-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x128-timegraph_0001.png" alt="mono-fast-128x128-timegraph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64-detail_0001.png" alt="mono-fast-128x64-detail 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64-graph_0001.png" alt="mono-fast-128x64-graph 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64-minimal_0001.png" alt="mono-fast-128x64-minimal 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64-overview_0001.png" alt="mono-fast-128x64-overview 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64-timegraph_0001.png" alt="mono-fast-128x64-timegraph 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-avg-thermo_0001.png" alt="mono-fast-64x128-avg-thermo 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-heatmap_0001.png" alt="mono-fast-64x128-heatmap 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-leds_0001.png" alt="mono-fast-64x128-leds 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-minimal_0001.png" alt="mono-fast-64x128-minimal 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-spark_0001.png" alt="mono-fast-64x128-spark 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128-thermometer_0001.png" alt="mono-fast-64x128-thermometer 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x32-minimal_0001.png" alt="mono-fast-128x32-minimal 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-32x128-minimal_0001.png" alt="mono-fast-32x128-minimal 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/thermal/mono-slow-800x480-detail_0001.png" alt="mono-slow-800x480-detail 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-800x480-graph_0001.png" alt="mono-slow-800x480-graph 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-800x480-minimal_0001.png" alt="mono-slow-800x480-minimal 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-800x480-overview_0001.png" alt="mono-slow-800x480-overview 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-480x320-detail_0001.png" alt="mono-slow-480x320-detail 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-480x320-graph_0001.png" alt="mono-slow-480x320-graph 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-480x320-minimal_0001.png" alt="mono-slow-480x320-minimal 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-480x320-overview_0001.png" alt="mono-slow-480x320-overview 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-avg-thermo_0001.png" alt="mono-slow-320x480-avg-thermo 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-heatmap_0001.png" alt="mono-slow-320x480-heatmap 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-leds_0001.png" alt="mono-slow-320x480-leds 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-minimal_0001.png" alt="mono-slow-320x480-minimal 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-spark_0001.png" alt="mono-slow-320x480-spark 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480-thermometer_0001.png" alt="mono-slow-320x480-thermometer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x240-detail_0001.png" alt="mono-slow-320x240-detail 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x240-graph_0001.png" alt="mono-slow-320x240-graph 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x240-minimal_0001.png" alt="mono-slow-320x240-minimal 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x240-overview_0001.png" alt="mono-slow-320x240-overview 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-avg-thermo_0001.png" alt="mono-slow-240x320-avg-thermo 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-heatmap_0001.png" alt="mono-slow-240x320-heatmap 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-leds_0001.png" alt="mono-slow-240x320-leds 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-minimal_0001.png" alt="mono-slow-240x320-minimal 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-spark_0001.png" alt="mono-slow-240x320-spark 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320-thermometer_0001.png" alt="mono-slow-240x320-thermometer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x240-detail_0001.png" alt="mono-slow-240x240-detail 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x240-graph_0001.png" alt="mono-slow-240x240-graph 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x240-minimal_0001.png" alt="mono-slow-240x240-minimal 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x240-overview_0001.png" alt="mono-slow-240x240-overview 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x135-detail_0001.png" alt="mono-slow-240x135-detail 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x135-graph_0001.png" alt="mono-slow-240x135-graph 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x135-minimal_0001.png" alt="mono-slow-240x135-minimal 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x135-overview_0001.png" alt="mono-slow-240x135-overview 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-avg-thermo_0001.png" alt="mono-slow-135x240-avg-thermo 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-heatmap_0001.png" alt="mono-slow-135x240-heatmap 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-leds_0001.png" alt="mono-slow-135x240-leds 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-minimal_0001.png" alt="mono-slow-135x240-minimal 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-spark_0001.png" alt="mono-slow-135x240-spark 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240-thermometer_0001.png" alt="mono-slow-135x240-thermometer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x128-detail_0001.png" alt="mono-slow-160x128-detail 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x128-graph_0001.png" alt="mono-slow-160x128-graph 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x128-minimal_0001.png" alt="mono-slow-160x128-minimal 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x128-overview_0001.png" alt="mono-slow-160x128-overview 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-avg-thermo_0001.png" alt="mono-slow-128x160-avg-thermo 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-heatmap_0001.png" alt="mono-slow-128x160-heatmap 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-leds_0001.png" alt="mono-slow-128x160-leds 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-minimal_0001.png" alt="mono-slow-128x160-minimal 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-spark_0001.png" alt="mono-slow-128x160-spark 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160-thermometer_0001.png" alt="mono-slow-128x160-thermometer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x128-detail_0001.png" alt="mono-slow-128x128-detail 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x128-graph_0001.png" alt="mono-slow-128x128-graph 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x128-minimal_0001.png" alt="mono-slow-128x128-minimal 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x128-overview_0001.png" alt="mono-slow-128x128-overview 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x80-detail_0001.png" alt="mono-slow-160x80-detail 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x80-graph_0001.png" alt="mono-slow-160x80-graph 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x80-minimal_0001.png" alt="mono-slow-160x80-minimal 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x80-overview_0001.png" alt="mono-slow-160x80-overview 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-avg-thermo_0001.png" alt="mono-slow-80x160-avg-thermo 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-heatmap_0001.png" alt="mono-slow-80x160-heatmap 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-leds_0001.png" alt="mono-slow-80x160-leds 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-minimal_0001.png" alt="mono-slow-80x160-minimal 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-spark_0001.png" alt="mono-slow-80x160-spark 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160-thermometer_0001.png" alt="mono-slow-80x160-thermometer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x64-detail_0001.png" alt="mono-slow-128x64-detail 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x64-graph_0001.png" alt="mono-slow-128x64-graph 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x64-minimal_0001.png" alt="mono-slow-128x64-minimal 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x64-overview_0001.png" alt="mono-slow-128x64-overview 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x64_0001.png" alt="mono-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-avg-thermo_0001.png" alt="mono-slow-64x128-avg-thermo 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-heatmap_0001.png" alt="mono-slow-64x128-heatmap 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-leds_0001.png" alt="mono-slow-64x128-leds 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-minimal_0001.png" alt="mono-slow-64x128-minimal 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-spark_0001.png" alt="mono-slow-64x128-spark 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128-thermometer_0001.png" alt="mono-slow-64x128-thermometer 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x32-minimal_0001.png" alt="mono-slow-128x32-minimal 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-32x128-minimal_0001.png" alt="mono-slow-32x128-minimal 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/thermal/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->




## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Visual presentation style controlling the thermal data layout and detail level | (auto-selected) | color-fast-320x240-overview, color-fast-320x240-timegraph, color-fast-240x320-thermometer, color-fast-240x320-spark, color-fast-240x320-heatmap, color-fast-240x320-leds, color-fast-240x320-avg-thermo, mono-slow-128x64-compact, mono-fast-128x128-detail, grayscale-slow-296x128-overview, grayscale-fast-400x300-overview |
| `font` | string | Font selection (auto or a registered font ID) | auto | any valid string (auto or a registered font ID) |
| `refresh_ms` | int | Sampling interval in milliseconds controlling how often thermal zones are polled | 2000 | 500–120000 |
| `warn_threshold` | int | Warning temperature threshold in °C; must be strictly less than `crit_threshold` (rejected if not) | 70 | 0 or above (must be < crit_threshold) |
| `crit_threshold` | int | Critical temperature threshold in °C; must be strictly greater than `warn_threshold` | 90 | 0 or above (must be > warn_threshold) |
| `unit` | string | Temperature display unit | C | C, F |
| `fgcolor` | string | Foreground color palette for thermal zone visuals on color panels | thermal | thermal, cyan, green, amber, red, white, none |
| `show_led` | bool | Show LED activity indicator in the top-right corner blinking on each refresh cycle | true | true, false |
| `show_refresh_bar` | bool | Show refresh progress bar at bottom edge indicating time until next sample | true | true, false |

Thermal also accepts the shared `border_*` keys described in [Border Frame](../configuration/border-frame.md).

Configure options via the CLI:

```sh
cyberhudctl display thermal <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Activate the thermal display mode on the main panel:

```sh
cyberhudctl display set 0 thermal
```

Select the overview layout for a 320×240 color panel:

```sh
cyberhudctl display thermal style=color-fast-320x240-overview
```

Switch to the time-graph variant on a 320×240 color panel:

```sh
cyberhudctl display thermal style=color-fast-320x240-timegraph
```

Use the monochrome style for a 128×64 OLED:

```sh
cyberhudctl display thermal style=mono-slow-128x64-compact
```

Select a portrait thermometer layout for a 240×320 color panel:

```sh
cyberhudctl display thermal style=color-fast-240x320-thermometer
```

Display temperatures in Fahrenheit:

```sh
cyberhudctl display thermal unit=F
```

Set a faster 1-second refresh rate:

```sh
cyberhudctl display thermal refresh_ms=1000
```

Configure custom warning and critical thresholds:

```sh
cyberhudctl display thermal warn_threshold=60 crit_threshold=85
```

Set the foreground color to cyan for a different cyberpunk look:

```sh
cyberhudctl display thermal fgcolor=cyan
```

Disable the LED activity indicator:

```sh
cyberhudctl display thermal show_led=false
```

Hide the refresh progress bar:

```sh
cyberhudctl display thermal show_refresh_bar=false
```

Combine multiple options in a single command:

```sh
cyberhudctl display thermal style=color-fast-320x240-timegraph unit=F refresh_ms=1000
```

Query all current settings (zero arguments returns the active configuration):

```sh
cyberhudctl display thermal
```

This returns all key=value pairs reflecting the active configuration, for example:

```
OK thermal style=color-fast-320x240-overview font=auto refresh_ms=2000 warn_threshold=70 crit_threshold=90 unit=C fgcolor=thermal show_led=true show_refresh_bar=true
```

## Temperature Sources

The thermal mode reads from the Linux kernel's sysfs thermal interface at `/sys/class/thermal/`.

Each `thermal_zone*` directory represents one thermal sensor exposed by the kernel. Common zone types include `x86_pkg_temp` (CPU package), `acpitz` (ACPI thermal zone), `cpu-thermal` (ARM SoC), and `iwlwifi_1` (wireless adapter). The directory contains:

- **`temp`** — current temperature as an integer in millidegrees Celsius (e.g., `72000` = 72.0°C). The thermal mode divides this value by 1000 to obtain degrees Celsius.
- **`type`** — a label string identifying the sensor (e.g., `x86_pkg_temp`). If this file is missing or empty, the directory basename (e.g., `thermal_zone0`) is used as the label.
- **`trip_point_*_temp`** and **`trip_point_*_type`** — kernel-defined temperature thresholds that trigger firmware or kernel actions. Common trip point types:
    - **critical** — hardware shutdown threshold set by the BIOS/firmware to prevent physical damage.
    - **hot** — a pre-critical threshold that may trigger aggressive throttling.
    - **passive** — a lower threshold that triggers CPU frequency scaling or fan speed increases.

Trip point values are also stored in millidegrees. The thermal mode reads up to 20 trip points per zone and uses the critical trip point (if present) as a safety floor for the effective critical threshold.

## Threshold Behavior

The thermal mode classifies each zone's temperature into three severity levels:

| Level | Condition | Color | Visual Indicator |
|-------|-----------|-------|------------------|
| Normal | temp < warn_threshold | Green (0,255,0) | Standard text and progress bar |
| Warning | warn_threshold ≤ temp < effective critical | Yellow (255,255,0) | Yellow text and progress bar fill |
| Critical | temp ≥ effective critical | Red (255,0,0) | Red text, red progress bar fill, blinking filled square |

The **effective critical threshold** for each zone is `min(crit_threshold, kernel_critical_trip_point)`. If the kernel reports a critical trip point lower than your configured `crit_threshold`, the kernel value takes precedence for that zone. This ensures the display alerts you before hardware-level protection kicks in.

The blinking indicator (a filled square glyph adjacent to the temperature) alternates visibility on each render cycle when a zone reaches critical severity, providing an unmistakable visual alarm in the overview and detail styles.

If `warn_threshold` is set equal to or greater than `crit_threshold`, the warning level is effectively disabled — all temperatures below critical are treated as normal.

## Widgets

The thermal mode uses widget-based sprite compositing to render visual indicators alongside the temperature data.

### LED Activity Indicator

A small circular LED (6px diameter) positioned in the top-right corner of the content area indicates active sampling. It blinks alternately on each sample tick — appearing as "on" for even ticks and "off" for odd ticks — confirming the display is live. On color panels, the LED is colored by the highest-severity zone's color (green, yellow, or red). On monochrome panels, it uses the panel's native foreground color.

The LED is suppressed if its bounding rectangle would overlap a text row, or if the content area is narrower than 6 pixels. Disable it with `show_led=false`.

### Refresh Progress Bar

A 4px-tall horizontal bar at the bottom of the content area shows elapsed time until the next sample. It fills from left to right across the full content width, reaching 100% just before a new snapshot is collected. On color panels, the bar foreground uses the active foreground color (severity green when fgcolor is "thermal", opaque white when fgcolor is "none"). On monochrome panels, it renders in the panel's native foreground.

The refresh bar is suppressed automatically when the effective content height is less than 48 pixels. Disable it with `show_refresh_bar=false`.

### Border Frame

Thermal's frame is the shared [border frame](../configuration/border-frame.md), off unless you turn it on with `border=true`. The frame is an overlay drawn at the panel edge; thermal's content keeps its normal layout.

## Font Selection

The thermal mode uses adaptive font selection to maximize readability:

- **auto** (default) — `fontselect.Select()` chooses the largest bitmap font that fits the panel width while maintaining a minimum of 3 visible rows (or 1 row in minimal style). The font is recalculated on each render to respond to configuration or panel size changes.
- **Registered font ID** — if a valid registered font is specified, that font is used directly.
- **Unrecognized font ID** — falls back to automatic selection as if set to "auto".
- **Zero PixelHeight or RowHeight** — uses the default ASCII 5×7 font without calling fontselect.

In minimal style, the font selection uses MinVisibleRows=1, allowing the largest possible font for a single centered temperature value.

## Layout Behavior

The thermal mode optimizes space usage automatically:

- **Row truncation** — in overview style, if more thermal zones exist than fit the panel height, only the first N zones (by zone ID) are displayed.
- **Vertical centering** — content is centered vertically within the available panel space.
- **Horizontal centering** — in minimal style, the temperature value is centered both horizontally and vertically.
- **Adaptive fonts** — the largest available font fitting the panel width is selected on each render cycle.

## Panel Compatibility

The thermal mode works on all panels regardless of input controls. It does not require buttons, joystick, or any specific resolution — the selected style adapts its rendering to fit the available display area. On monochrome panels, temperature values render as text without color-coded heat mapping. On slow-refresh panels, the graph style produces static snapshots that refresh at the configured interval rather than animating.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED (128×32, 128×64, 128×128) | Fully supported — temperature text and graph rendered in white, periodic refresh |
| MonoSlow | Slow-refresh monochrome (122×250, 176×264, 200×200, 296×128, 400×300, 480×800, 800×480) | Fully supported — static temperature display, updates at configured refresh_ms interval |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — grayscale temperature rendering with graph support |
| GrayscaleSlow | Slow-refresh grayscale (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static grayscale temperature frame, updates at refresh interval |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — color-mapped temperature (blue→green→red gradient) with animated graph |
| ColorSlow | Slow-refresh color (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static color temperature frame, updates at refresh interval |

On panels with joystick or button inputs, physical controls provide quick access to styles:

- **Left / Right** — cycle through styles (overview → detail → graph → minimal, wrapping around)
- **Secondary** — navigate to the menu

!!! tip
    Use `refresh_ms=5000` or higher on battery-powered setups to reduce sampling frequency and save power.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Cycle](cycle.md) — auto-cycles through modes including thermal
