# Attract Cube

A translucent cube tumbles in 3D with illuminated edges and a subtle glow.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/attract_cube/color-fast-240x240.gif" alt="color-fast-240x240 animation" width="240" height="240" style="width:min(100%,480px)">
  <figcaption>color-fast-240x240</figcaption>
</figure>
<!-- snapshot-hero:end -->


## Options

--8<-- "_generated/options/attract_cube.md"

The last five are the attract kit's effect switches. They are off by default, so the mode keeps its own look; switch any on to add it. The mode plays continuously, so `crt` and `glitch` only shape how it first arrives, and `glitch` adds occasional signal glitches while it plays.

```sh
cyberhudctl display set 0 attract_cube base_color=amber
cyberhudctl display config main.0 'base_color=#ff6600'
```

Quote hex values in shells where `#` starts a comment. All cube faces, edges,
and glow derive from the base color. Very dark colors may be hard to see.

## Panel Compatibility

Fast-refresh color and grayscale displays show the animated cube; slow-refresh
color and grayscale panels show a static initial frame. Grayscale uses a
neutral high-contrast palette independent of `base_color`. Monochrome displays
use a one-bit wireframe; fast-refresh panels animate and slow-refresh panels
show a static initial frame. Monochrome also ignores `base_color`.

The mode registers surface styles for the standard landscape and portrait
display resolutions, including tiny LED matrices. Other region dimensions
render at their actual size using the panel's own capability.
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x320-2s_0001.png" alt="color-fast-480x320-2s 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x320-4s_0001.png" alt="color-fast-480x320-4s 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x320-8s_0001.png" alt="color-fast-480x320-8s 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x320-initial_0001.png" alt="color-fast-480x320-initial 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-2s_0001.png" alt="color-fast-320x240-2s 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-4s_0001.png" alt="color-fast-320x240-4s 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-8s_0001.png" alt="color-fast-320x240-8s 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-amber_0001.png" alt="color-fast-320x240-amber 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-custom_0001.png" alt="color-fast-320x240-custom 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-initial_0001.png" alt="color-fast-320x240-initial 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240-red_0001.png" alt="color-fast-320x240-red 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x240-2s_0001.png" alt="color-fast-240x240-2s 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x240-4s_0001.png" alt="color-fast-240x240-4s 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x240-8s_0001.png" alt="color-fast-240x240-8s 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x240-initial_0001.png" alt="color-fast-240x240-initial 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-16x8_0001.png" alt="color-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-8x16_0001.png" alt="color-fast-8x16 8x16" loading="lazy">
      <figcaption>8x16</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-13x9_0001.png" alt="color-fast-13x9 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-fast-9x13_0001.png" alt="color-fast-9x13 9x13" loading="lazy">
      <figcaption>9x13</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-200x200-4s_0001.png" alt="color-slow-200x200-4s 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-200x200-initial_0001.png" alt="color-slow-200x200-initial 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-320x240-4s_0001.png" alt="grayscale-fast-320x240-4s 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-128x64-4s_0001.png" alt="grayscale-fast-128x64-4s 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-128x64-initial_0001.png" alt="grayscale-fast-128x64-initial 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-64x128_0001.png" alt="grayscale-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-16x8_0001.png" alt="grayscale-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-8x16_0001.png" alt="grayscale-fast-8x16 8x16" loading="lazy">
      <figcaption>8x16</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-15x7_0001.png" alt="grayscale-fast-15x7 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-fast-7x15_0001.png" alt="grayscale-fast-7x15 7x15" loading="lazy">
      <figcaption>7x15</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-320x240-4s_0001.png" alt="grayscale-slow-320x240-4s 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-128x64-4s_0001.png" alt="grayscale-slow-128x64-4s 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/grayscale-slow-128x64-initial_0001.png" alt="grayscale-slow-128x64-initial 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-128x64-4s_0001.png" alt="mono-fast-128x64-4s 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-128x64-initial_0001.png" alt="mono-fast-128x64-initial 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-128x32-4s_0001.png" alt="mono-fast-128x32-4s 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-16x8_0001.png" alt="mono-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-8x16-4s_0001.png" alt="mono-fast-8x16-4s 8x16" loading="lazy">
      <figcaption>8x16</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-fast-8x16_0001.png" alt="mono-fast-8x16 8x16" loading="lazy">
      <figcaption>8x16</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/attract_cube/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-480x800_0001.png" alt="mono-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-400x300_0001.png" alt="mono-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-300x400_0001.png" alt="mono-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-264x176_0001.png" alt="mono-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-176x264_0001.png" alt="mono-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-200x200-4s_0001.png" alt="mono-slow-200x200-4s 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-200x200-initial_0001.png" alt="mono-slow-200x200-initial 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-200x200_0001.png" alt="mono-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-296x128_0001.png" alt="mono-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-128x296_0001.png" alt="mono-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-250x122-4s_0001.png" alt="mono-slow-250x122-4s 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-250x122_0001.png" alt="mono-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-122x250_0001.png" alt="mono-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-212x104_0001.png" alt="mono-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/attract_cube/mono-slow-104x212_0001.png" alt="mono-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->


