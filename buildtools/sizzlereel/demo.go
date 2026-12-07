package main

import (
	"image"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"time"
)

// demo is a mode's snapshot animation decoded into whole frames on a
// timeline. A still is one frame that lasts forever.
type demo struct {
	size   image.Point
	frames []*image.RGBA
	// ends[i] is when frame i stops showing; the last is the loop's length.
	ends []time.Duration
}

func (d *demo) length() time.Duration {
	if len(d.ends) == 0 {
		return 0
	}
	return d.ends[len(d.ends)-1]
}

// at is the frame showing t into the demo, looping.
func (d *demo) at(t time.Duration) *image.RGBA {
	if len(d.frames) == 1 || d.length() <= 0 {
		return d.frames[0]
	}
	t %= d.length()
	for i, end := range d.ends {
		if t < end {
			return d.frames[i]
		}
	}
	return d.frames[len(d.frames)-1]
}

// loadGIF decodes every frame of a GIF into a whole picture, honouring each
// frame's disposal, on a timeline of the frames' delays.
func loadGIF(path string) (*demo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	g, err := gif.DecodeAll(f)
	if err != nil {
		return nil, err
	}
	bounds := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	d := &demo{size: bounds.Size()}
	canvas := image.NewRGBA(bounds)
	var t time.Duration
	for i, fr := range g.Image {
		var saved *image.RGBA
		disposal := byte(0)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			saved = image.NewRGBA(bounds)
			copy(saved.Pix, canvas.Pix)
		}
		draw.Draw(canvas, fr.Bounds(), fr, fr.Bounds().Min, draw.Over)
		shown := image.NewRGBA(bounds)
		copy(shown.Pix, canvas.Pix)
		d.frames = append(d.frames, shown)

		delay := 10 * time.Millisecond * time.Duration(g.Delay[i])
		if delay <= 0 {
			delay = 100 * time.Millisecond // browsers' fallback for a zero delay
		}
		t += delay
		d.ends = append(d.ends, t)

		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, fr.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = saved
		}
	}
	return d, nil
}

// loadStill decodes a PNG snapshot as a one-frame demo.
func loadStill(path string) (*demo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Rect, img, b.Min, draw.Src)
	return &demo{size: rgba.Rect.Size(), frames: []*image.RGBA{rgba}}, nil
}

// demoSegment plays a demo on the board's screen for at least minimum: whole
// loops of an animation, or minimum of a still.
func demoSegment(b board, d *demo, minimum time.Duration) segment {
	length := minimum
	if loop := d.length(); loop > 0 && len(d.frames) > 1 {
		loops := max(1, int((minimum+loop-1)/loop))
		length = time.Duration(loops) * loop
	}
	n := max(1, int(length/frameInterval))
	return segment{
		frames: n,
		render: func(i int) *image.RGBA {
			img := image.NewRGBA(b.img.Rect)
			copy(img.Pix, b.img.Pix)
			draw.Draw(img, b.screen, d.at(time.Duration(i)*frameInterval), image.Point{}, draw.Src)
			return img
		},
	}
}
