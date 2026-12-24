package source

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"io"
	"time"

	// Decoders for every format the mode accepts.
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

const (
	// MaxPixels bounds a picture's size before it is decoded, so a huge file
	// cannot exhaust memory.
	MaxPixels = 50_000_000
	// MaxBytes bounds a picture file's size.
	MaxBytes = 64 << 20
	// MaxFrames bounds the frames kept of an animated picture; the rest are
	// dropped.
	MaxFrames = 120
	// minDelay is the shortest frame delay honoured. Shorter ones (browsers
	// treat them the same way) are taken as a tenth of a second.
	minDelay = 20 * time.Millisecond
)

// Extensions are the file name extensions of the formats the mode reads.
var Extensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"}

// Clip is a decoded picture. A still has one frame; an animated GIF has one
// per frame, each already composed over the ones before it.
type Clip struct {
	Frames []image.Image
	// Delays is how long each frame shows; empty for a still.
	Delays []time.Duration
}

// Duration is the length of one play of the clip: zero for a still.
func (c Clip) Duration() time.Duration {
	var d time.Duration
	for _, x := range c.Delays {
		d += x
	}
	return d
}

// FrameAt is the index of the frame showing elapsed after the clip starts,
// which loops.
func (c Clip) FrameAt(elapsed time.Duration) int {
	return FrameAt(c.Delays, elapsed)
}

// FrameAt is the index of the frame showing elapsed into a clip of frames that
// show for delays each, looping.
func FrameAt(delays []time.Duration, elapsed time.Duration) int {
	var total time.Duration
	for _, d := range delays {
		total += d
	}
	if total <= 0 || len(delays) < 2 {
		return 0
	}
	if elapsed < 0 {
		elapsed = 0
	}
	elapsed %= total
	for i, d := range delays {
		if elapsed < d {
			return i
		}
		elapsed -= d
	}
	return len(delays) - 1
}

// Decode reads a PNG, JPEG, GIF, WebP or BMP picture. An animated GIF
// keeps its frames.
func Decode(r io.Reader) (Clip, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Clip{}, err
	}
	if len(data) > MaxBytes {
		return Clip{}, fmt.Errorf("image file is larger than %d bytes", MaxBytes)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Clip{}, fmt.Errorf("unsupported image (PNG, JPEG, GIF, WebP or BMP required): %w", err)
	}
	if cfg.Width*cfg.Height > MaxPixels {
		return Clip{}, fmt.Errorf("image is %dx%d, larger than %d pixels", cfg.Width, cfg.Height, MaxPixels)
	}
	if format == "gif" {
		return decodeGIF(bytes.NewReader(data))
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Clip{}, fmt.Errorf("failed to decode %s: %w", format, err)
	}
	return Clip{Frames: []image.Image{img}}, nil
}

// decodeGIF composes each frame of a GIF over the ones before it, as its
// disposal methods say.
func decodeGIF(r io.Reader) (Clip, error) {
	g, err := gif.DecodeAll(r)
	if err != nil {
		return Clip{}, fmt.Errorf("failed to decode gif: %w", err)
	}
	if len(g.Image) == 0 {
		return Clip{}, fmt.Errorf("gif has no frames")
	}
	w, h := g.Config.Width, g.Config.Height
	if w <= 0 || h <= 0 {
		b := g.Image[0].Bounds()
		w, h = b.Max.X, b.Max.Y
	}
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	var clip Clip
	for i, f := range g.Image {
		if len(clip.Frames) >= MaxFrames {
			break
		}
		disposal := byte(gif.DisposalNone)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		var saved []byte
		if disposal == gif.DisposalPrevious {
			saved = append(saved, canvas.Pix...)
		}
		draw.Draw(canvas, f.Bounds(), f, f.Bounds().Min, draw.Over)
		frame := image.NewRGBA(canvas.Rect)
		copy(frame.Pix, canvas.Pix)
		clip.Frames = append(clip.Frames, frame)
		delay := minDelay
		if i < len(g.Delay) {
			delay = time.Duration(g.Delay[i]) * 10 * time.Millisecond
		}
		if delay < minDelay {
			delay = 100 * time.Millisecond
		}
		clip.Delays = append(clip.Delays, delay)
		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, f.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, saved)
		}
	}
	if len(clip.Frames) == 1 {
		clip.Delays = nil
	}
	return clip, nil
}
