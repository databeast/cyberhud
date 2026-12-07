package source

import (
	"fmt"
	"sync"

	"github.com/boombuler/barcode/qr"
)

// ECLevel is a QR error-correction level. Higher levels survive more damage
// and dirt but make the code denser, so it renders at a smaller module size.
type ECLevel string

const (
	ECLow      ECLevel = "low"
	ECMedium   ECLevel = "medium"
	ECQuartile ECLevel = "quartile"
	ECHigh     ECLevel = "high"
)

// AllowedECLevels lists the valid error-correction levels, lowest first.
var AllowedECLevels = []string{string(ECLow), string(ECMedium), string(ECQuartile), string(ECHigh)}

func (l ECLevel) valid() bool {
	for _, a := range AllowedECLevels {
		if string(l) == a {
			return true
		}
	}
	return false
}

func (l ECLevel) level() qr.ErrorCorrectionLevel {
	switch l {
	case ECLow:
		return qr.L
	case ECQuartile:
		return qr.Q
	case ECHigh:
		return qr.H
	default:
		return qr.M
	}
}

// Matrix is an encoded QR code: N x N modules, true for a dark module. It
// carries no quiet zone; the style adds that when it draws.
type Matrix struct {
	N    int
	dark []bool
}

// Dark reports whether module (x, y) is dark. Out of range is light.
func (m Matrix) Dark(x, y int) bool {
	if x < 0 || y < 0 || x >= m.N || y >= m.N {
		return false
	}
	return m.dark[y*m.N+x]
}

// Empty reports whether the matrix holds no modules.
func (m Matrix) Empty() bool { return m.N == 0 }

var encodeCache = struct {
	sync.Mutex
	payload Payload
	level   ECLevel
	matrix  Matrix
	ok      bool
}{}

// Encode builds the QR matrix for p. The last result is cached, because the
// mode asks for the same code on every frame until it cycles.
func Encode(p Payload, level ECLevel) (Matrix, error) {
	if !level.valid() {
		level = ECMedium
	}
	encodeCache.Lock()
	defer encodeCache.Unlock()
	if encodeCache.ok && encodeCache.payload == p && encodeCache.level == level {
		return encodeCache.matrix, nil
	}
	code, err := qr.Encode(string(p), level.level(), qr.Auto)
	if err != nil {
		return Matrix{}, fmt.Errorf("too long to encode")
	}
	b := code.Bounds()
	n := b.Dx()
	m := Matrix{N: n, dark: make([]bool, n*n)}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			r, _, _, _ := code.At(b.Min.X+x, b.Min.Y+y).RGBA()
			m.dark[y*n+x] = r == 0
		}
	}
	encodeCache.payload, encodeCache.level, encodeCache.matrix, encodeCache.ok = p, level, m, true
	return m, nil
}
