// Package scene draws the cube: a translucent cube tumbling in 3D.
package scene

import (
	"image"
	"image/draw"

	"github.com/databeast/cyberhud/display/modes/attract_cube/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Scene is the cube's scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "cube",
	Palette: kit.Palette{BG: kit.RGB(0x02060A), Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { drawCube(c, p) }
	return sc
}

// drawCube renders the cube at c.T onto the backdrop: a hard 1-bit wireframe
// on a 1-bit panel, a neutral white cube on a grayscale one, and on a colour
// panel the cube re-hued to the base colour. The angles are linear in time,
// so the tumble never repeats a beat.
func drawCube(c *kit.Canvas, p source.Policy) {
	var img *image.RGBA
	switch c.Depth {
	case panelcap.DepthMono1:
		img = source.RenderMonoFrame(c.W, c.H, c.T)
	case panelcap.DepthGray:
		img = source.RenderGrayscaleFrame(c.W, c.H, c.T)
	default:
		_, base, err := source.ParseBaseColor(p.BaseColor)
		if err != nil {
			_, base, _ = source.ParseBaseColor(source.DefaultPolicy().BaseColor)
		}
		img = source.RenderFrame(c.W, c.H, c.T, base)
	}
	draw.Draw(c.Back, c.Back.Rect, img, image.Point{}, draw.Src)
}
