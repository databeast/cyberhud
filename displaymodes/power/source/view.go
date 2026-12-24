package source

import (
	"fmt"
	"image/color"
	"strings"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/runtime/host"
)

// The sub-styles. The plain (unnamed) style is the overview.
const (
	// SubBattery is the battery: voltage, charge and the voltage trend.
	SubBattery = "battery"
	// SubRails is the supply's condition: undervoltage and throttle flags,
	// and the other power supplies the kernel knows.
	SubRails = "rails"
	// SubEvents is the timeline of power events in the kernel log.
	SubEvents = "events"
	// SubUSB is the USB ports and devices that have faulted.
	SubUSB = "usb"
)

// Row is one line of text a style places. Short is the form for a panel too
// narrow for Text; it is empty when Text has no shorter form.
type Row struct {
	Text, Short string
	Severity    host.Severity
	// Icon is the icon-font glyph drawn beside the row on panels with room
	// for it; zero for none.
	Icon rune
}

// PipState is what one pip of the view's pip strip shows.
type PipState int

const (
	// PipEmpty is a condition that has not happened, or a charge segment not
	// filled.
	PipEmpty PipState = iota
	// PipFilled is a filled charge segment.
	PipFilled
	// PipActive is a condition happening now, or the charge segment being
	// filled. It blinks on a fast panel.
	PipActive
	// PipSeen is a condition that happened since boot and is not happening
	// now.
	PipSeen
)

// View is what a style places: the mode's data for one sub-style, resolved
// against the policy, so a style never reads either.
type View struct {
	// Sub is the sub-style the view was built for.
	Sub string
	// Headline is the line the panel is about, drawn first and largest.
	Headline Row
	// Rows follow the headline, most important first. A style sheds rows from
	// the end when the panel is short.
	Rows []Row
	// Graph is the battery voltage history scaled to [0,1], oldest first, or
	// nil when the sub-style has no graph or the battery reports no voltage.
	Graph []float64
	// Empty, when set, is the whole view: what to say when the sub-style has
	// nothing to show. Headline, Rows and Graph are then unused.
	Empty string
	// Accent is the color of a healthy state.
	Accent color.RGBA

	// Glyph is the icon-font glyph that stands for the whole view, drawn big
	// on panels with room for it; zero for none. GlyphBlink makes it blink
	// on a fast panel, which a critical state asks for.
	Glyph      rune
	GlyphBlink bool
	// Pips is a strip of small indicators under the text: the four throttle
	// conditions, or the segments of a battery's charge. Empty for none.
	Pips []PipState
	// Frame is the animated presentation at one frame instant, resolved by
	// the mode; its zero value is the settled frame.
	Frame Frame
}

// ViewFor resolves a snapshot into the view of one sub-style ("" is the
// overview).
func ViewFor(sub string, s Snapshot, p Policy) View {
	v := View{Sub: sub, Accent: p.ColorAccent.RGBA()}
	if !s.OK {
		v.Empty = "NO DATA"
		return v
	}
	switch sub {
	case SubBattery:
		batteryView(&v, s, p)
	case SubRails:
		railsView(&v, s, p)
	case SubEvents:
		eventsView(&v, s)
	case SubUSB:
		usbView(&v, s)
	default:
		overviewView(&v, s, p)
	}
	return v
}

// hasAnySource reports whether the snapshot has anything to say about power.
func hasAnySource(s Snapshot) bool {
	return s.HasThrottle || s.Battery.Present || s.LogReadable || len(s.Supplies) > 0
}

func overviewView(v *View, s Snapshot, p Policy) {
	if !hasAnySource(s) {
		v.Empty = "NO POWER DATA"
		return
	}
	findings := Assess(s, p.LowBattery)
	v.Headline = headlineOf(findings)
	v.Glyph, v.GlyphBlink = glyphOf(findings)
	if s.HasThrottle {
		v.Pips = throttlePips(s.Throttle)
		v.Rows = append(v.Rows, voltRow(s.Throttle))
		v.Rows = append(v.Rows, throttleRow(s.Throttle))
	}
	if b := s.Battery; b.Present {
		v.Rows = append(v.Rows, batteryRow(b, p.LowBattery))
	}
	if s.LogReadable {
		v.Rows = append(v.Rows, usbRow(s))
	}
}

func batteryView(v *View, s Snapshot, p Policy) {
	b := s.Battery
	if !b.Present {
		v.Empty = "NO BATTERY"
		return
	}
	sev := batterySeverity(b, p.LowBattery)
	v.Headline = Row{Text: batteryText(b), Short: batteryShort(b), Severity: sev}
	v.Glyph, v.GlyphBlink = batteryGlyph(b), sev == host.SeverityCritical
	v.Pips = chargePips(b)
	v.Rows = append(v.Rows, Row{Text: stateText(b), Icon: stateIcon(b)})
	if b.HasCurrent {
		v.Rows = append(v.Rows, Row{
			Text: fmt.Sprintf("Draw %.2fA", abs(float64(b.Current))), Short: fmt.Sprintf("%.2fA", abs(float64(b.Current))),
			Icon: font.IconElectricBolt,
		})
	}
	if b.Name != "" {
		v.Rows = append(v.Rows, Row{Text: b.Name, Icon: font.IconMemory})
	}
	v.Graph = graphOf(b.History)
}

func railsView(v *View, s Snapshot, p Policy) {
	if !s.HasThrottle && len(s.Supplies) == 0 {
		v.Empty = "NO RAIL DATA"
		return
	}
	findings := Assess(s, p.LowBattery)
	v.Headline = headlineOf(findings)
	v.Glyph, v.GlyphBlink = glyphOf(findings)
	if s.HasThrottle {
		t := s.Throttle
		v.Pips = throttlePips(t)
		for _, c := range throttleConditions {
			state, sev := flagState(t, c.flag, c.nowSev)
			v.Rows = append(v.Rows, Row{Text: c.name + " " + state, Short: c.short + " " + state, Severity: sev, Icon: c.icon})
		}
	}
	for _, sup := range s.Supplies {
		state := "off"
		if sup.HasOnline && sup.Online {
			state = "on"
		}
		v.Rows = append(v.Rows, Row{Text: fmt.Sprintf("%s %s", sup.Name, state), Short: state, Icon: supplyIcon(sup.Kind)})
	}
}

// throttleConditions are the four throttle conditions in the order the rails
// rows and the pip strip show them.
var throttleConditions = []struct {
	name, short string
	flag        host.Throttle
	nowSev      host.Severity
	icon        rune
}{
	{"Undervolt", "UV", host.ThrottleUndervoltage, host.SeverityCritical, font.IconBolt},
	{"Freq cap", "Cap", host.ThrottleFreqCapped, host.SeverityWarn, font.IconSpeed},
	{"Throttle", "Thr", host.ThrottleThrottled, host.SeverityWarn, font.IconTrendingDown},
	{"Temp limit", "Tmp", host.ThrottleSoftTempLimit, host.SeverityWarn, font.IconThermostat},
}

// throttlePips is one pip per throttle condition: lit and blinking while it is
// happening, marked when it has happened since boot, hollow when it has not.
func throttlePips(t host.Throttle) []PipState {
	out := make([]PipState, len(throttleConditions))
	for i, c := range throttleConditions {
		switch {
		case t.Active(c.flag):
			out[i] = PipActive
		case t.Occurred(c.flag):
			out[i] = PipSeen
		}
	}
	return out
}

// chargeSegments is how many segments the battery's charge pips are.
const chargeSegments = 10

// chargePips is the battery's charge as segments: a segment is filled once the
// charge reaches it, and a charging battery blinks the segment it is filling.
// Nil when the battery reports no charge.
func chargePips(b Battery) []PipState {
	if !b.HasCharge {
		return nil
	}
	full := int(b.Charge) * chargeSegments / 100
	out := make([]PipState, chargeSegments)
	for i := 0; i < full && i < chargeSegments; i++ {
		out[i] = PipFilled
	}
	if b.State == StateCharging && full < chargeSegments {
		out[full] = PipActive
	}
	return out
}

// glyphOf is the glyph for a findings list: the worst finding's, or the
// healthy bolt. A critical finding blinks it.
func glyphOf(f []Finding) (glyph rune, blink bool) {
	if len(f) == 0 {
		return font.IconBolt, false
	}
	return f[0].Glyph, f[0].Severity == host.SeverityCritical
}

// batteryLevelGlyphs are the icon font's battery glyphs from empty to nearly
// full.
var batteryLevelGlyphs = [...]rune{
	font.IconBattery0Bar, font.IconBattery1Bar, font.IconBattery2Bar, font.IconBattery3Bar,
	font.IconBattery4Bar, font.IconBattery5Bar, font.IconBattery6Bar,
}

// batteryGlyph is the glyph for a battery's state: charging, low, or its level.
func batteryGlyph(b Battery) rune {
	switch {
	case b.State == StateCharging:
		return font.IconBatteryChargingFull
	case !b.HasCharge:
		return font.IconBatteryUnknown
	case b.Charge <= criticalCharge:
		return font.IconBatteryAlert
	case b.Charge >= 97:
		return font.IconBatteryFull
	}
	return batteryLevelGlyphs[int(b.Charge)*(len(batteryLevelGlyphs)-1)/100]
}

// stateIcon is the icon of a battery's state row.
func stateIcon(b Battery) rune {
	switch b.State {
	case StateCharging:
		return font.IconTrendingUp
	case StateDischarging:
		return font.IconTrendingDown
	case StateFull:
		return font.IconCheckCircle
	}
	switch b.Trend {
	case TrendRising:
		return font.IconTrendingUp
	case TrendFalling:
		return font.IconTrendingDown
	}
	return font.IconTrendingFlat
}

func supplyIcon(k host.SupplyKind) rune {
	if k == host.SupplyUSB {
		return font.IconUsb
	}
	return font.IconPower
}

// eventIcon is the icon of an event row.
func eventIcon(k host.PowerEventKind) rune {
	switch k {
	case host.EventUndervoltage:
		return font.IconBolt
	case host.EventVoltageNormal:
		return font.IconCheckCircle
	case host.EventUSBOverCurrent:
		return font.IconWarning
	default:
		return font.IconUsbOff
	}
}

func eventsView(v *View, s Snapshot) {
	if !s.LogReadable {
		v.Empty = "NO KERNEL LOG"
		return
	}
	if len(s.Events) == 0 {
		v.Headline = Row{Text: "NO EVENTS", Short: "NONE", Severity: host.SeverityOK}
		v.Glyph = font.IconCheckCircle
		return
	}
	v.Headline = Row{Text: fmt.Sprintf("EVENTS %d", len(s.Events)), Short: fmt.Sprintf("EV %d", len(s.Events)), Severity: host.SeverityWarn}
	v.Glyph = font.IconHistory
	for _, ev := range s.Events {
		age := Age(s.At.Sub(ev.When))
		label := eventLabel(ev.Kind)
		r := Row{Text: age + " " + label, Short: age + " " + label, Severity: eventSeverity(ev.Kind), Icon: eventIcon(ev.Kind)}
		if subj := subjectOf(ev); subj != "" {
			r.Text += " " + subj
		}
		v.Rows = append(v.Rows, r)
	}
}

func usbView(v *View, s Snapshot) {
	if !s.LogReadable {
		v.Empty = "NO KERNEL LOG"
		return
	}
	type tally struct {
		subject string
		count   int
		last    host.PowerEvent
	}
	var order []string
	byKey := map[string]*tally{}
	for i := len(s.Events) - 1; i >= 0; i-- { // oldest first, so last ends newest
		ev := s.Events[i]
		if ev.Kind != host.EventUSBOverCurrent && ev.Kind != host.EventUSBFault {
			continue
		}
		key := subjectOf(ev)
		t, ok := byKey[key]
		if !ok {
			t = &tally{subject: key}
			byKey[key] = t
			order = append(order, key)
		}
		t.count++
		t.last = ev
	}
	if len(order) == 0 {
		v.Headline = Row{Text: "USB OK", Short: "OK", Severity: host.SeverityOK}
		v.Glyph = font.IconUsb
		return
	}
	v.Headline = Row{Text: fmt.Sprintf("USB %d FAULTED", len(order)), Short: fmt.Sprintf("USB %d", len(order)), Severity: host.SeverityWarn}
	v.Glyph = font.IconUsbOff
	// Newest fault first.
	for i := len(order) - 1; i >= 0; i-- {
		t := byKey[order[i]]
		name := t.subject
		if name == "" {
			name = "usb"
		}
		age := Age(s.At.Sub(t.last.When))
		text := fmt.Sprintf("%s x%d %s", name, t.count, age)
		short := fmt.Sprintf("x%d %s", t.count, age)
		rowSev := host.SeverityWarn
		if t.last.Kind == host.EventUSBOverCurrent && s.At.Sub(t.last.When) <= FaultWindow {
			rowSev = host.SeverityCritical
		}
		icon := font.IconUsb
		if rowSev == host.SeverityCritical {
			icon = font.IconUsbOff
			v.GlyphBlink = true
		}
		v.Rows = append(v.Rows, Row{Text: text, Short: short, Severity: rowSev, Icon: icon})
	}
}

// headlineOf is the headline for a findings list: the worst finding, or the
// healthy state.
func headlineOf(f []Finding) Row {
	if len(f) == 0 {
		return Row{Text: "POWER OK", Short: "OK", Severity: host.SeverityOK}
	}
	return Row{Text: f[0].Text, Short: f[0].Short, Severity: f[0].Severity}
}

// flagState says whether one throttle condition is happening, has happened, or
// has not.
func flagState(t host.Throttle, flag host.Throttle, nowSev host.Severity) (string, host.Severity) {
	switch {
	case t.Active(flag):
		return "NOW", nowSev
	case t.Occurred(flag):
		return "seen", host.SeverityWarn
	default:
		return "ok", host.SeverityOK
	}
}

func voltRow(t host.Throttle) Row {
	state, sev := flagState(t, host.ThrottleUndervoltage, host.SeverityCritical)
	return Row{Text: "Volt " + state, Short: "UV " + state, Severity: sev, Icon: font.IconBolt}
}

func throttleRow(t host.Throttle) Row {
	for _, flag := range []host.Throttle{host.ThrottleThrottled, host.ThrottleFreqCapped, host.ThrottleSoftTempLimit} {
		if state, sev := flagState(t, flag, host.SeverityWarn); sev != host.SeverityOK {
			return Row{Text: "Throttle " + state, Short: "Thr " + state, Severity: sev, Icon: font.IconSpeed}
		}
	}
	return Row{Text: "Throttle ok", Short: "Thr ok", Icon: font.IconSpeed}
}

func batteryRow(b Battery, low int) Row {
	return Row{Text: "Batt " + batteryText(b), Short: batteryShort(b), Severity: batterySeverity(b, low), Icon: batteryGlyph(b)}
}

// batteryShort is a battery's charge alone, or its voltage when it reports
// no charge: "72%".
func batteryShort(b Battery) string {
	if b.HasCharge {
		return fmt.Sprintf("%d%%", b.Charge)
	}
	return batteryText(b)
}

func usbRow(s Snapshot) Row {
	n := recentEvents(s, host.EventUSBOverCurrent) + recentEvents(s, host.EventUSBFault)
	if n == 0 {
		return Row{Text: "USB ok", Icon: font.IconUsb}
	}
	return Row{Text: fmt.Sprintf("USB %d fault", n), Short: fmt.Sprintf("USB x%d", n), Severity: host.SeverityWarn, Icon: font.IconUsbOff}
}

// batteryText is a battery's voltage and charge: "3.92V 72%".
func batteryText(b Battery) string {
	var parts []string
	if b.HasVoltage {
		parts = append(parts, fmt.Sprintf("%.2fV", float64(b.Voltage)))
	}
	if b.HasCharge {
		parts = append(parts, fmt.Sprintf("%d%%", b.Charge))
	}
	if len(parts) == 0 {
		return "?"
	}
	return strings.Join(parts, " ")
}

// stateText is what a battery is doing, with the voltage trend when the state
// came from it.
func stateText(b Battery) string {
	if b.State == StateUnknown {
		return "Trend " + b.Trend.String()
	}
	return strings.ToUpper(b.State.String()[:1]) + b.State.String()[1:]
}

func batterySeverity(b Battery, low int) host.Severity {
	if !b.HasCharge || b.State == StateCharging {
		return host.SeverityOK
	}
	switch {
	case b.Charge <= criticalCharge:
		return host.SeverityCritical
	case int(b.Charge) <= low:
		return host.SeverityWarn
	default:
		return host.SeverityOK
	}
}

func eventLabel(k host.PowerEventKind) string {
	switch k {
	case host.EventUndervoltage:
		return "UNDERVOLT"
	case host.EventVoltageNormal:
		return "NORMAL"
	case host.EventUSBOverCurrent:
		return "OVERCURRENT"
	default:
		return "USB FAULT"
	}
}

func eventSeverity(k host.PowerEventKind) host.Severity {
	if k == host.EventVoltageNormal {
		return host.SeverityOK
	}
	return host.SeverityWarn
}

// subjectOf is the USB device or port an event names, without the leading
// "usb " that every subject carries.
func subjectOf(ev host.PowerEvent) string {
	return strings.TrimPrefix(strings.TrimPrefix(ev.Subject, "usb "), "hub ")
}

// graphMinSpan is the least voltage range a graph spans, so a steady battery
// draws a flat line rather than amplified noise.
const graphMinSpan host.Volts = 0.1

// graphOf scales a voltage history to [0,1] across its own range, widened to
// at least [graphMinSpan] and centred on the data.
func graphOf(h []host.Volts) []float64 {
	if len(h) < 2 {
		return nil
	}
	lo, hi := h[0], h[0]
	for _, x := range h {
		lo, hi = min(lo, x), max(hi, x)
	}
	if span := hi - lo; span < graphMinSpan {
		pad := (graphMinSpan - span) / 2
		lo, hi = lo-pad, hi+pad
	}
	out := make([]float64, len(h))
	for i, x := range h {
		out[i] = float64((x - lo) / (hi - lo))
	}
	return out
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
