package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"os"
	"os/exec"
	"strconv"
)

// board is the hardware the demos play on: the rasterised board and the
// rectangle of its panel's pixels.
type board struct {
	img    *image.RGBA
	screen image.Rectangle
}

// loadBoard rasterises the board SVG with FFmpeg and finds its screen: the
// rect with id="screen". The screen must sit outside any transform, in the
// SVG's own pixel units, so its attributes are the panel's position and size
// on the rasterised board.
func loadBoard(path string) (board, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return board{}, err
	}
	screen, err := findScreen(src)
	if err != nil {
		return board{}, fmt.Errorf("%s: %w", path, err)
	}
	img, err := rasterise(path)
	if err != nil {
		return board{}, fmt.Errorf("rasterise %s: %w", path, err)
	}
	if !screen.In(img.Rect) {
		return board{}, fmt.Errorf("%s: screen %v lies outside the %v board", path, screen, img.Rect.Size())
	}
	if img.Rect.Dx()%2 != 0 || img.Rect.Dy()%2 != 0 {
		return board{}, fmt.Errorf("%s: board is %v; the video needs even dimensions", path, img.Rect.Size())
	}
	return board{img: img, screen: screen}, nil
}

// loadBoardGeometry is a board with no picture: just the SVG's size and its
// screen rectangle, read without rasterising.
func loadBoardGeometry(path string) (board, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return board{}, err
	}
	screen, err := findScreen(src)
	if err != nil {
		return board{}, fmt.Errorf("%s: %w", path, err)
	}
	dec := xml.NewDecoder(bytes.NewReader(src))
	for {
		tok, err := dec.Token()
		if err != nil {
			return board{}, fmt.Errorf("%s: no svg element: %w", path, err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Local != "svg" {
			continue
		}
		var w, h int
		for _, a := range el.Attr {
			switch a.Name.Local {
			case "width":
				w, _ = strconv.Atoi(a.Value)
			case "height":
				h, _ = strconv.Atoi(a.Value)
			}
		}
		if w <= 0 || h <= 0 {
			return board{}, fmt.Errorf("%s: svg width and height are not whole pixels", path)
		}
		return board{img: image.NewRGBA(image.Rect(0, 0, w, h)), screen: screen}, nil
	}
}

// findScreen returns the rectangle of the SVG's rect with id="screen".
func findScreen(src []byte) (image.Rectangle, error) {
	dec := xml.NewDecoder(bytes.NewReader(src))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return image.Rectangle{}, fmt.Errorf(`no rect with id="screen"`)
		}
		if err != nil {
			return image.Rectangle{}, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Local != "rect" {
			continue
		}
		attr := map[string]string{}
		for _, a := range el.Attr {
			attr[a.Name.Local] = a.Value
		}
		if attr["id"] != "screen" {
			continue
		}
		var v [4]int
		for i, k := range []string{"x", "y", "width", "height"} {
			n, err := strconv.Atoi(attr[k])
			if err != nil {
				return image.Rectangle{}, fmt.Errorf("screen %s=%q is not a whole number of pixels", k, attr[k])
			}
			v[i] = n
		}
		return image.Rect(v[0], v[1], v[0]+v[2], v[1]+v[3]), nil
	}
}

// rasterise renders the SVG at its own size through FFmpeg's librsvg decoder.
func rasterise(path string) (*image.RGBA, error) {
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error",
		"-i", path, "-frames:v", "1", "-f", "image2pipe", "-c:v", "png", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		return nil, err
	}
	rgba := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(rgba, rgba.Rect, img, img.Bounds().Min, draw.Src)
	return rgba, nil
}
