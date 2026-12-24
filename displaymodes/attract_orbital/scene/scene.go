package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the orbital track scene: a dotted world map, a satellite drawing
// its ground track across it over one orbit, and a ground station it passes.
// As it comes into range the station's footprint ring picks it up, and a line
// from station to satellite marks the lock with its elevation and azimuth.
var Scene = kit.Scene{
	ID: "orbital",
	Palette: kit.Palette{
		BG: kit.RGB(0x050810), Dim: kit.RGB(0x2B3A66), Mid: kit.RGB(0x7C9CFF), Hi: kit.RGB(0xFFFFFF),
		Accent: kit.RGB(0xFFC247), Warn: kit.RGB(0xFF5A4D),
		Glow: kit.RGBA(0x7C9CFF, 0x80), GhostL: kit.RGB(0xFF5A4D), GhostR: kit.RGB(0xC0D0FF),
	},
	Poster: passAt,
	Draw:   drawOrbital,
}

const (
	// The land mask's grid: 3 degree cells, 120 columns from 180W, 60 rows
	// from 90N.
	maskStep = 3.0
	// The map shows rows maskTop..maskEnd of it: 78N to 60S.
	maskTop, maskEnd = 4, 50
	latTop           = 90 - maskTop*maskStep
	latBot           = 90 - maskEnd*maskStep

	// The orbit: inclination, altitude in kilometres, and how far the Earth
	// turns under it in one revolution, in degrees. The satellite makes one
	// revolution in a run.
	incl  = 51.6 * math.Pi / 180
	alt   = 408
	drift = 22.9
	// lon0 is where the track starts, chosen so the pass falls over land.
	lon0 = -61

	// passAt is how far through the run the satellite is over the station.
	passAt = 0.62
	// footprint is the station's range in degrees of arc; lockDeg is how
	// close the satellite is for a lock.
	footprint = 22.0
	lockDeg   = 14.0
	// stationOff is how far north of the pass's ground point the station sits.
	stationOff = 3.0
)

// sat is a point on the Earth, in degrees.
type sat struct{ lat, lon float64 }

func wrapLon(l float64) float64 {
	l = math.Mod(l+180, 360)
	if l < 0 {
		l += 360
	}
	return l - 180
}

// at is the satellite's ground point at progress p of its one revolution.
func at(p float64) sat {
	u := 2 * math.Pi * p
	lat := math.Asin(math.Sin(incl) * math.Sin(u))
	lon := math.Atan2(math.Cos(incl)*math.Sin(u), math.Cos(u))*180/math.Pi + lon0 - drift*p
	return sat{lat * 180 / math.Pi, wrapLon(lon)}
}

// arc is the great-circle distance between a and b, in degrees.
func arc(a, b sat) float64 {
	r := math.Pi / 180
	h := math.Pow(math.Sin((b.lat-a.lat)*r/2), 2) +
		math.Cos(a.lat*r)*math.Cos(b.lat*r)*math.Pow(math.Sin(wrapLon(b.lon-a.lon)*r/2), 2)
	return 2 * math.Asin(math.Min(1, math.Sqrt(h))) / r
}

func hemi(v float64, pos, neg string) string {
	if v < 0 {
		return fmt.Sprintf("%02.0f%s", -v, neg)
	}
	return fmt.Sprintf("%02.0f%s", v, pos)
}

func drawOrbital(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	text := !c.Small()

	// The satellite and the station now.
	s := at(c.P)
	gp := at(passAt)
	gs := sat{gp.lat + stationOff, gp.lon}
	d := arc(s, gs)
	inRange := d < footprint
	locked := d < lockDeg

	// Where the map goes: the largest 360:138 rectangle in the room there is.
	var t kit.Type
	margin := max(th*2, c.W/25)
	var hy, fy, readY int
	top, bot := th, c.H-th
	left, right := th, c.W-th
	if text {
		t = c.Type(7)
		hy = th * 2
		fy = c.H - t.H() - c.H/40
		readY = fy - t.H() - th*3
		top, bot = hy+t.H()+th*3, readY-th*3
		left, right = margin, c.W-margin
	}
	span := latTop - latBot
	mw := min(right-left, int(float64(bot-top)*360/span))
	mh := int(float64(mw) * span / 360)
	if mw < 4 || mh < 2 {
		return
	}
	mx0, my0 := left+(right-left-mw)/2, top+(bot-top-mh)/2
	toPx := func(p sat) image.Point {
		return image.Pt(mx0+int((p.lon+180)/360*float64(mw)), my0+int((latTop-p.lat)/span*float64(mh)))
	}

	// The land, as a lattice of dots.
	pitch := max(2, th*2)
	dot := max(1, pitch/2)
	for j := 0; j*pitch < mh; j++ {
		lat := latTop - (float64(j)+0.5)*float64(pitch)/float64(mh)*span
		row := int((90 - lat) / maskStep)
		if row < 0 || row >= len(land) {
			continue
		}
		for i := 0; i*pitch < mw; i++ {
			lon := -180 + (float64(i)+0.5)*float64(pitch)/float64(mw)*360
			col := int((lon + 180) / maskStep)
			if col < 0 || col >= len(land[row]) || land[row][col] != '#' {
				continue
			}
			x, y := mx0+i*pitch, my0+j*pitch
			kit.Fill(c.Back, image.Rect(x, y, x+dot, y+dot), pal.Dim)
		}
	}

	// The ground track over the whole orbit: bright behind the satellite, faint
	// ahead of it.
	const samples = 360
	pastCol := pal.Mid
	futureCol := c.Mix(pal.BG, pal.Mid, 0.45)
	for k := 0; k <= samples; k++ {
		p := float64(k) / samples
		if p > c.P && c.Mono && k%3 != 0 {
			continue
		}
		pt := toPx(at(p))
		col := futureCol
		if p <= c.P {
			col = pastCol
		}
		kit.Fill(c.Back, image.Rect(pt.X, pt.Y, pt.X+dot, pt.Y+dot), col)
	}

	// The station, and the satellite's footprint ring around the satellite.
	sp, gpx := toPx(s), toPx(gs)
	pxPerDeg := float64(mw) / 360
	ringCol := c.Mix(pal.BG, pal.Mid, 0.5)
	if inRange {
		ringCol = pal.Accent
	}
	fr := int(footprint * pxPerDeg)
	kit.Ring(c.Fore, sp.X, sp.Y, max(0, fr-max(1, th)), fr, ringCol)

	g := max(2, th*3)
	kit.Box(c.Fore, image.Rect(gpx.X-g, gpx.Y-g, gpx.X+g, gpx.Y+g), th, pal.Accent)
	kit.Disc(c.Fore, gpx.X, gpx.Y, max(1, th), pal.Accent)
	if locked {
		kit.Line(c.Fore, sp.X, sp.Y, gpx.X, gpx.Y, th, pal.Accent)
		if kit.Blink(c.T, 0.6) {
			kit.Box(c.Fore, image.Rect(gpx.X-g*2, gpx.Y-g*2, gpx.X+g*2, gpx.Y+g*2), th, pal.Accent)
		}
	}

	// The satellite.
	kit.Disc(c.Fore, sp.X, sp.Y, max(1, th*2), pal.Hi)
	kit.Ring(c.Fore, sp.X, sp.Y, max(1, th*3), max(2, th*4), pal.Mid)

	if !text {
		if locked && kit.Blink(c.T, 0.6) {
			kit.Box(c.Fore, image.Rect(0, 0, c.W, c.H), th, pal.Accent)
		}
		return
	}

	pick := func(avail int, opts ...string) string {
		for _, o := range opts {
			if t.Width(len(o)) <= avail {
				return o
			}
		}
		return opts[len(opts)-1]
	}
	avail := c.W - 2*margin

	// Header.
	kit.Text(c.Fore, t, pick(avail-t.Width(len("SAT-7"))-t.Adv()*2, "ORBITAL TRACK", "ORBIT", ""), margin, hy, pal.Mid)
	kit.Text(c.Fore, t, "SAT-7", c.W-margin-t.Width(len("SAT-7")), hy, pal.Hi)

	// Position of the satellite, and the lock's geometry once in range.
	pos := fmt.Sprintf("LAT %s LON %s  ALT %dKM", hemi(s.lat, "N", "S"), hemi(s.lon, "E", "W"), alt)
	if t.Width(len(pos)) > avail {
		pos = fmt.Sprintf("%s %s", hemi(s.lat, "N", "S"), hemi(s.lon, "E", "W"))
	}
	kit.TextC(c.Fore, t, pos, c.W/2, readY, pal.Mid)

	el := int(math.Max(0, math.Min(90, 90*(1-d/footprint))))
	dx := wrapLon(s.lon-gs.lon) * math.Cos(gs.lat*math.Pi/180)
	az := math.Mod(math.Atan2(dx, s.lat-gs.lat)*180/math.Pi+360, 360)
	var status string
	statusCol := pal.Mid
	switch {
	case locked:
		status = pick(avail, fmt.Sprintf("LOCK ACQUIRED EL %02d AZ %03.0f", el, az),
			fmt.Sprintf("LOCK EL %02d AZ %03.0f", el, az), fmt.Sprintf("LOCK EL %02d", el), "LOCK")
		statusCol = pal.Accent
	case inRange:
		status, statusCol = pick(avail, "AOS GROUND STATION GS-1", "AOS GS-1", "AOS"), pal.Accent
	case c.P > passAt:
		status = pick(avail, "LOS PASS COMPLETE", "LOS", "LOS")
	default:
		status = pick(avail, "TRACKING SAT-7", "TRACKING", "TRK")
	}
	if !locked || kit.Blink(c.T, 1.0) {
		kit.TextC(c.Fore, t, status, c.W/2, fy, statusCol)
	}
}
