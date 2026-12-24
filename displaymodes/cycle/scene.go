package cycle

import (
	"fmt"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// defaultSceneName is how the console writes and reads the default set, the
// policy's own Modes and Interval, as the active scene.
const defaultSceneName = "default"

// Scene is a named cycle set a user defines: the modes to rotate through, and
// optionally how long each stays.
type Scene struct {
	Name     string
	Modes    []string      // mode IDs in rotation order; empty = every mode the region may show
	Interval time.Duration // 0 = the policy Interval
}

// validSceneName reports whether name is usable: letters, digits, '-' and
// '_' only, so it survives the console's space-split lines, and not the name
// of the default set.
func validSceneName(name string) bool {
	if name == "" || strings.EqualFold(name, defaultSceneName) {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// scene returns the scene called name, compared case-insensitively.
func (p Policy) scene(name string) (Scene, bool) {
	for _, s := range p.Scenes {
		if strings.EqualFold(s.Name, name) {
			return s, true
		}
	}
	return Scene{}, false
}

// loop is the active set: the modes to rotate through (empty = all the region
// allows) and the interval between moves.
func (p Policy) loop() ([]string, time.Duration) {
	if s, ok := p.scene(p.Scene); ok {
		if s.Interval > 0 {
			return s.Modes, normalizeInterval(s.Interval)
		}
		return s.Modes, normalizeInterval(p.Interval)
	}
	return p.Modes, normalizeInterval(p.Interval)
}

// sceneOrder is the order next_scene steps through: the default set (""),
// then each scene as defined.
func (p Policy) sceneOrder() []string {
	order := make([]string, 0, len(p.Scenes)+1)
	order = append(order, "")
	for _, s := range p.Scenes {
		order = append(order, s.Name)
	}
	return order
}

// shiftScene returns the scene name delta steps from the active one in
// sceneOrder, wrapping.
func (p Policy) shiftScene(delta int) string {
	order := p.sceneOrder()
	at := 0
	for i, name := range order {
		if strings.EqualFold(name, p.Scene) {
			at = i
			break
		}
	}
	return order[((at+delta)%len(order)+len(order))%len(order)]
}

// normalizeScenes drops scenes with a bad or repeated name (the first of a
// name wins), cleans each scene's modes and interval, and caps the count.
func normalizeScenes(in []Scene) []Scene {
	var out []Scene
	seen := map[string]bool{}
	for _, s := range in {
		key := strings.ToLower(s.Name)
		if !validSceneName(s.Name) || seen[key] || len(out) >= maxScenes {
			continue
		}
		seen[key] = true
		s.Modes = dedup(s.Modes)
		if s.Interval > 0 {
			s.Interval = normalizeInterval(s.Interval)
		}
		out = append(out, s)
	}
	return out
}

// sceneCodec is the active scene's name: "default" or empty for the default
// set, otherwise a name. That the scene exists is checked against the whole
// policy (see validatePolicy), because a codec sees one value.
func sceneCodec() policykit.Codec[string] {
	c := policykit.String(func(s string) string {
		if s != "" && !strings.EqualFold(s, defaultSceneName) && !validSceneName(s) {
			return "must be default or a scene name (letters, digits, - and _)"
		}
		return ""
	})
	parse := c.Parse
	c.Parse = func(s string) (string, error) {
		v, err := parse(s)
		if err != nil || strings.EqualFold(v, defaultSceneName) {
			return "", err
		}
		return v, nil
	}
	c.Format = func(s string) string {
		if s == "" {
			return defaultSceneName
		}
		return s
	}
	c.Usage = "default|scene-name"
	return c
}

// validatePolicy rejects a console command that would make a scene active
// that is not defined. A restored or programmatic policy that does is repaired
// by normalization instead, because Set cannot fail.
func validatePolicy(p Policy) string {
	if p.Scene == "" || strings.EqualFold(p.Scene, defaultSceneName) {
		return ""
	}
	if _, ok := p.scene(p.Scene); !ok {
		return fmt.Sprintf("no scene %q (define it with: cycle scene add <name> modes=<id,id,...>)", p.Scene)
	}
	return ""
}

// scenesCodec is the scene list. Its one text form is
// "name:id,id@interval;name:id,id", which the console key, the web form and
// the saved policy all use; the console also edits scenes one at a time
// through the scene sub-commands.
func scenesCodec() policykit.Codec[[]Scene] {
	parse := func(s string) ([]Scene, error) {
		var out []Scene
		for _, entry := range strings.Split(s, ";") {
			if entry = strings.TrimSpace(entry); entry == "" {
				continue
			}
			name, rest, _ := strings.Cut(entry, ":")
			modes, interval, _ := strings.Cut(rest, "@")
			sc := Scene{Name: strings.TrimSpace(name), Modes: splitModes(modes)}
			if !validSceneName(sc.Name) {
				return nil, fmt.Errorf("bad scene name %q", sc.Name)
			}
			for _, m := range sc.Modes {
				if _, known := catalog.Describe(m); !known || strings.EqualFold(m, ModeID) {
					return nil, fmt.Errorf("scene %s: %q is not a mode a scene can hold", sc.Name, m)
				}
			}
			if interval = strings.TrimSpace(interval); interval != "" {
				d, err := time.ParseDuration(interval)
				if err != nil || d < MinInterval {
					return nil, fmt.Errorf("scene %s: interval must be a duration of at least %v", sc.Name, MinInterval)
				}
				sc.Interval = d
			}
			out = append(out, sc)
		}
		return out, nil
	}
	format := func(scenes []Scene) string {
		parts := make([]string, len(scenes))
		for i, s := range scenes {
			parts[i] = s.Name + ":" + strings.Join(s.Modes, ",")
			if s.Interval > 0 {
				parts[i] += "@" + s.Interval.String()
			}
		}
		return strings.Join(parts, ";")
	}
	return policykit.Codec[[]Scene]{
		Type:   "string",
		Parse:  parse,
		Format: format,
		Encode: func(scenes []Scene) any { return format(scenes) },
		Decode: func(a any) ([]Scene, bool) {
			text, ok := a.(string)
			if !ok {
				return nil, false
			}
			// A saved policy keeps what it can: a mode the catalog does not
			// know is dropped from its scene, not the whole list.
			var out []Scene
			for _, entry := range strings.Split(text, ";") {
				name, rest, _ := strings.Cut(strings.TrimSpace(entry), ":")
				modes, interval, _ := strings.Cut(rest, "@")
				sc := Scene{Name: strings.TrimSpace(name)}
				for _, m := range splitModes(modes) {
					if _, known := catalog.Describe(m); known {
						sc.Modes = append(sc.Modes, m)
					}
				}
				if d, err := time.ParseDuration(strings.TrimSpace(interval)); err == nil {
					sc.Interval = d
				}
				out = append(out, sc)
			}
			return out, true
		},
		Usage: "name:id,id@interval;...",
	}
}

// splitModes reads a comma-separated mode list, dropping empty entries.
func splitModes(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
