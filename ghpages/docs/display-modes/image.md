# Image

Displays images on the panel: one picture, an animated GIF, or a slideshow of files, directories and pictures pushed as data, with a choice of transitions between them. Useful for splash screens, logos, photo frames, or custom artwork. Content is supplied through the CLI.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/image/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->



## Quick Start

```sh
cyberhudctl display set 0 image
```

## How It Works

The image mode shows externally supplied PNG, JPEG, GIF, WebP and BMP images, each fitted to the panel by the `fit` option and drawn as a full-panel sprite.

The images come from sources you add through the console command (`cyberhudctl display image add ...`):

- **A file**: `image add file <path>`.
- **A directory**: `image add file <directory>` shows every image directly inside it, by name. The directory is read again every 10 seconds, so images dropped into it join the show without a command.
- **Pushed data**: `image add base64 <data>` holds the image in memory. It is not saved with the policy, so it is gone after a restart.

`image set file|base64 <data>` replaces everything with that one source. `image remove <number|path>` drops a source (numbers are those of `image list`), and `image clear` removes all images and restores the default policy. File and directory paths are saved with the policy by `freeze policy`.

With one image the mode shows it still. With more, it moves through them as a slideshow: each image stays up for `dwell` seconds, in list order or shuffled (`order`), and the change between two is the `transition`: `cut`, `fade`, `push-left`, `push-right`, `push-up`, `push-down`, `wipe`, `scan`, `iris`, `blinds`, `dissolve`, `glitch`, or `random` for a different one each time. `transition_ms` sets how long it takes. With `loop=false` the show stops on its last image. An image that cannot be read is skipped.

An animated GIF plays its own frames, and stays up for at least one full play (longer if the dwell is longer). `animate=false` shows only its first frame. At most the first 120 frames are kept. The next image is loaded while the current one is up, so a transition does not wait on a large file.

When there is no image (or after a `clear` command), the mode shows a single text row "(no image)" as a placeholder.

The **default** sub-style renders the image without decoration; the **bordered** sub-style turns on the shared [border frame](../configuration/border-frame.md) by default. Whenever a frame is drawn, whether from `substyle=bordered` or `border=true`, the image is inset by the frame's width (8 pixels, or 20 with `border_inner`) so the two do not overlap. Panels smaller than 16×16 pixels draw no frame. Within the content area, the `fit` option decides how an image fills it: **scale** (default) scales the whole image to the largest size that keeps its aspect ratio, centered; **fill** scales it to cover the area and crops the overflow equally on both sides; **stretch** fills the area ignoring proportions; **center** draws at native size, centered; and **truncate** draws at native size from the top left and clips any overflow. Any part of the area the image does not cover, and any transparent part of the image, shows the `background` color (black or white).

!!! tip
    Use `fit=scale` (the default) for most images to ensure the full content is visible. Switch to `fit=stretch` only when filling the entire panel area matters more than preserving proportions.

## Options

--8<-- "_generated/options/image.md"

The image mode also accepts the shared `border_*` keys described in [Border Frame](../configuration/border-frame.md).

Configure options via the CLI:

```sh
cyberhudctl display image <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Activate the image mode on the main region:

```sh
cyberhudctl display set 0 image
```

Scale an image to fit the panel while preserving aspect ratio:

```sh
cyberhudctl display image fit=scale
```

Stretch an image to fill the entire panel area:

```sh
cyberhudctl display image fit=stretch
```

Add a decorative border frame around the image:

```sh
cyberhudctl display image substyle=bordered
```

Combine fit and substyle options in one command:

```sh
cyberhudctl display image fit=scale substyle=bordered
```

Show a single file, replacing whatever was there:

```sh
cyberhudctl display image set file /home/pi/logo.png
```

Run a slideshow of a directory, shuffled, a new picture every 20 seconds:

```sh
cyberhudctl display image set file /home/pi/photos
cyberhudctl display image order=shuffle dwell=20
```

Add a second source, then list the sources:

```sh
cyberhudctl display image add file /home/pi/more-photos
cyberhudctl display image list
```

Push an image as data, without a file on the device:

```sh
cyberhudctl display image add base64 "$(base64 -w0 logo.png)"
```

Choose the transition and its length, or let each change pick its own:

```sh
cyberhudctl display image transition=iris transition_ms=1200
cyberhudctl display image transition=random
```

Fill the panel with each photo, cropping the overflow, and stop after the last one:

```sh
cyberhudctl display image fit=fill loop=false
```

Remove the first source (as numbered by `list`), or everything:

```sh
cyberhudctl display image remove 1
cyberhudctl display image clear
```

Query current image settings:

```sh
cyberhudctl display image
```

## Panel Compatibility

Image mode works on all panels. Image rendering adapts to the panel's pixel dimensions and color depth — on monochrome panels each pixel becomes on or off at the driver's brightness cutoff, with no dithering, so a photograph loses its shading; on grayscale panels, images are converted to luminance values. Larger panels show more detail, while smaller panels benefit from the `scale` fit policy to avoid clipping.

| Capability | Behavior |
|---|---|
| Mono | The image thresholded to on and off pixels. |
| Grayscale | The image converted to luminance. |
| Color | The image at the panel's native color depth. |

A slow panel is too slow and too wearing to change picture every few seconds, so there the dwell is never under 30 seconds, every change is a cut, and an animated GIF shows its first frame. A fast panel with a still picture, or a slideshow set to `cut`, renders at a relaxed pace; transitions and GIFs render at about 15 frames a second.

## Actions

The image mode advertises three actions. Bind them to a panel input as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Next style | `next_style` | Switch to the next sub-style |
| Next image | `next_image` | Move the slideshow on one image |
| Previous image | `prev_image` | Move the slideshow back one image |

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/image/color-fast-320x240-stretch_0001.png" alt="color-fast-320x240-stretch 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/image/color-fast-240x240-scale-bordered_0001.png" alt="color-fast-240x240-scale-bordered 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/image/mono-fast-128x64-truncate_0001.png" alt="mono-fast-128x64-truncate 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->

















