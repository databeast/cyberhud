package scene

import "image"

// rect is the square cell of size n at (x, y).
func rect(x, y, n int) image.Rectangle { return image.Rect(x, y, x+n, y+n) }
