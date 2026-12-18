package panels

import (
	"errors"
	"fmt"
	"image"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// InputPins defines optional GPIO input pin assignments for a panel product.
type InputPins struct {
	Key1       string
	Key2       string
	Key3       string
	JoyUp      string
	JoyDown    string
	JoyLeft    string
	JoyRight   string
	JoyPressed string
}

// Any reports whether any input pin is assigned.
func (p InputPins) Any() bool {
	return p.Key1 != "" || p.Key2 != "" || p.Key3 != "" ||
		p.JoyUp != "" || p.JoyDown != "" || p.JoyLeft != "" ||
		p.JoyRight != "" || p.JoyPressed != ""
}

// Screen is one display of a panel product: its controller, how it is wired,
// the driver configuration handed to the controller's factory, and where it
// sits and how it is turned in the panel's virtual display.
type Screen struct {
	// Name names the screen within the panel. A single-screen panel's screen
	// may leave it empty; it is then "main".
	Name       string
	Controller Controller
	Wiring     Wiring
	// Driver is handed to the controller's factory untouched.
	Driver       driver.DriverConfig
	Orientations map[driver.Orientation]driver.OrientationConfig

	// Position is the screen's place in the virtual display; nil places the
	// panel's screens left to right. Either every screen of a panel declares
	// one or none does.
	Position *Position

	// Rotation is the clockwise rotation the flush path applies in software
	// before sending pixels to the hardware, when the logical orientation
	// differs from the hardware's native scan order. The region uses the
	// logical size; the flush path rotates to the hardware's.
	Rotation Rotation

	// Orientation records the user orientation Resolve applied to the screen
	// ("" when none was requested). The runtime reports it and starts live
	// orientation changes from it.
	Orientation driver.Orientation

	// MirrorX flips the screen left to right in software before sending
	// pixels to the hardware, for a hardware orientation that mirrors.
	MirrorX bool

	// PPI is the screen's pixels per inch; zero uses the panel's.
	PPI float64

	Policy ModePolicy
}

// Definition describes one board-level panel product.
type Definition struct {
	Name        string
	Description string
	// Screens are the panel's displays; a single-screen panel has exactly
	// one.
	Screens []Screen
	// LayoutName names a layout preset (see display/region presets) the
	// daemon slices each of the panel's screens into, unless the config gives
	// the screen a layout. Empty keeps one region per screen.
	LayoutName string
	Inputs     InputPins

	// PPI is the panel's pixels per inch, for screens that declare none.
	// Zero is undeclared.
	PPI float64

	// BootConfig lists the Raspberry Pi config.txt lines the panel needs
	// before the kernel can drive it, such as a device-tree overlay. It is
	// empty for panels cyberhud drives itself over SPI or I2C. The package
	// installer reads it through cyberhudd -boot-config.
	BootConfig []string
}

// Multi reports whether the panel has more than one screen.
func (d Definition) Multi() bool { return len(d.Screens) > 1 }

// Primary is the panel's first screen, the one a single-screen panel has.
func (d Definition) Primary() Screen {
	if len(d.Screens) == 0 {
		return Screen{}
	}
	return d.Screens[0]
}

// ControllerName names the panel's controller for reports: the screen's for a
// single-screen panel, "virtual" for a panel of several.
func (d Definition) ControllerName() string {
	if d.Multi() {
		return "virtual"
	}
	return string(d.Primary().Controller)
}

// Capability is what the panel's primary screen can show, from the driver
// registry. It is MonoSlow when the controller has no registered driver.
func (d Definition) Capability() panelcap.Capability {
	if d.Multi() {
		return panelcap.MonoSlow // as the "virtual" controller always reported
	}
	if meta, ok := driver.Get(string(d.Primary().Controller)); ok {
		return meta.Capability
	}
	return panelcap.MonoSlow
}

// controllerKnown reports whether the panel's controller has a registered
// driver.
func (d Definition) controllerKnown() bool {
	if d.Multi() {
		return false
	}
	_, ok := driver.Get(string(d.Primary().Controller))
	return ok
}

// RetainsWithoutPower reports whether the panel's controller keeps its image
// with no power applied, from the driver registry.
func (d Definition) RetainsWithoutPower() bool {
	meta, ok := driver.Get(string(d.Primary().Controller))
	return ok && meta.RetainsWithoutPower
}

// WithExcluded is screens with modes excluded on every one of them.
func WithExcluded(modes []string, screens ...Screen) []Screen {
	out := make([]Screen, len(screens))
	for i, s := range screens {
		s.Policy.Excluded = append(append([]string(nil), s.Policy.Excluded...), modes...)
		out[i] = s
	}
	return out
}

// Geometry is what the runtime and the region layer know of a screen: its
// size, turn and place, and what it can show. It carries no driver
// configuration; only hardware setup sees a Screen.
type Geometry struct {
	Name     string
	Size     image.Point
	Rotation Rotation
	// Orientation is the user orientation Resolve applied ("" for none).
	Orientation driver.Orientation
	MirrorX     bool
	Position    *Position
	PPI         float64
	Capability  panelcap.Capability
}

// Geometry is the screen's geometry. Size is the driver's configured size.
func (s Screen) Geometry() Geometry {
	g := Geometry{
		Name:        s.Name,
		Size:        image.Pt(s.Driver.Width, s.Driver.Height),
		Rotation:    s.Rotation,
		Orientation: s.Orientation,
		MirrorX:     s.MirrorX,
		PPI:         s.PPI,
	}
	if s.Position != nil {
		p := *s.Position
		g.Position = &p
	}
	if meta, ok := driver.Get(string(s.Controller.Normal())); ok {
		g.Capability = meta.Capability
	}
	return g
}

// Geometries is every screen's geometry, in screen order.
func (d Definition) Geometries() []Geometry {
	out := make([]Geometry, len(d.Screens))
	for i, s := range d.Screens {
		out[i] = s.Geometry()
	}
	return out
}

// Validate reports what is wrong with the definition: an empty name, no
// screens, a controller with no registered driver, an invalid rotation, a
// position on some screens but not others, or two screens at one position
// or with one name.
func (d Definition) Validate() error {
	var errs []error
	if strings.TrimSpace(d.Name) == "" {
		errs = append(errs, errors.New("empty name"))
	}
	if len(d.Screens) == 0 {
		errs = append(errs, errors.New("no screens"))
	}
	positioned := 0
	names := map[string]bool{}
	at := map[Position]bool{}
	for i, s := range d.Screens {
		if _, ok := driver.Get(string(s.Controller.Normal())); !ok {
			errs = append(errs, fmt.Errorf("screen %d: controller %q has no registered driver", i, s.Controller))
		}
		if !s.Rotation.Valid() {
			errs = append(errs, fmt.Errorf("screen %d: rotation %d", i, s.Rotation))
		}
		if s.Position != nil {
			positioned++
			if at[*s.Position] {
				errs = append(errs, fmt.Errorf("screen %d: position %+v taken by another screen", i, *s.Position))
			}
			at[*s.Position] = true
		}
		if n := strings.ToLower(strings.TrimSpace(s.Name)); d.Multi() {
			if n == "" {
				errs = append(errs, fmt.Errorf("screen %d: a screen of a multi-screen panel needs a name", i))
			} else if names[n] {
				errs = append(errs, fmt.Errorf("screen %d: name %q used twice", i, s.Name))
			}
			names[n] = true
		}
	}
	if positioned != 0 && positioned != len(d.Screens) {
		errs = append(errs, errors.New("some screens declare a position and some do not"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("panel %q: %w", d.Name, err)
	}
	return nil
}

var (
	defsMu sync.RWMutex
	defs   = map[string]Definition{}
)

// normalize is the definition as registered: its name and controllers
// lowercased and trimmed, a negative PPI zero.
func normalize(def Definition) Definition {
	def.Name = strings.ToLower(strings.TrimSpace(def.Name))
	def.PPI = max(def.PPI, 0)
	def.Screens = append([]Screen(nil), def.Screens...)
	for i := range def.Screens {
		def.Screens[i].Controller = def.Screens[i].Controller.Normal()
	}
	return def
}

// clone is a copy of def whose screens, and their lists and positions, the
// caller may change.
func clone(def Definition) Definition {
	def.Screens = append([]Screen(nil), def.Screens...)
	for i := range def.Screens {
		s := &def.Screens[i]
		s.Policy.Excluded = append([]string(nil), s.Policy.Excluded...)
		if s.Position != nil {
			p := *s.Position
			s.Position = &p
		}
	}
	def.BootConfig = append([]string(nil), def.BootConfig...)
	return def
}

// Register publishes one panel product definition. It panics on a definition
// that does not validate (see Validate) and on a name already registered: a
// panel file's mistake. Normalization happens here, once.
func Register(def Definition) {
	def = normalize(def)
	if err := def.Validate(); err != nil {
		panic("panels: " + err.Error())
	}
	defsMu.Lock()
	defer defsMu.Unlock()
	if _, dup := defs[def.Name]; dup {
		panic(fmt.Sprintf("panels: panel %q registered twice", def.Name))
	}
	defs[def.Name] = def
}

// Get returns a copy of one built-in panel definition by name.
func Get(name string) (Definition, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	defsMu.RLock()
	def, ok := defs[name]
	defsMu.RUnlock()
	if !ok {
		return Definition{}, fmt.Errorf("unknown panel %q (available: %s)", name, Supported())
	}
	return clone(def), nil
}

// All returns a copy of all registered panel definitions keyed by name.
func All() map[string]Definition {
	defsMu.RLock()
	defer defsMu.RUnlock()
	out := make(map[string]Definition, len(defs))
	for name, def := range defs {
		out[name] = clone(def)
	}
	return out
}

// Names returns supported panel names sorted ascending.
func Names() []string {
	all := All()
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Supported returns all panel names as CSV.
func Supported() string {
	return strings.Join(Names(), ", ")
}

// CalcPPI computes pixels-per-inch from resolution and physical diagonal size.
// Returns zero when any input is zero or negative.
func CalcPPI(pixelWidth, pixelHeight int, diagonalInches float64) float64 {
	if pixelWidth <= 0 || pixelHeight <= 0 || diagonalInches <= 0 {
		return 0
	}
	diagPixels := math.Sqrt(float64(pixelWidth*pixelWidth + pixelHeight*pixelHeight))
	return diagPixels / diagonalInches
}
