// Package ui provides both an interactive menu system for button-equipped
// ST7789 displays and a passive status dashboard for display-only setups.
package ui

import (
	"image/color"
)

// Colors used throughout the UI.
var (
	colBackground = color.RGBA{R: 0x00, G: 0x00, B: 0x1A, A: 0xFF} // dark navy
	colHighlight  = color.RGBA{R: 0x00, G: 0x7A, B: 0xCC, A: 0xFF} // bright blue
	colText       = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF} // white
	colBlack      = color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xFF} // pure black (monochrome text on bright bg)
)

const defaultRowHeight = 10
