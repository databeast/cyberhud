package console

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/internal/consoleproto"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// The config file keys the console writes. Every other key in the file is
// kept as it was.
const (
	keyPolicies    = "policies"
	keyDisplay     = "display"
	keyLayout      = "layout"
	keyOrientation = "orientation"
	keyBindings    = "bindings"
	keyInput       = "input"
	keyLongPress   = "long_press_ms"
	keyDoublePress = "double_press_ms"
)

// PanelBindings is one panel's input bindings, as "freeze bindings" writes
// them under bindings.<panel>.
type PanelBindings struct {
	Panel string
	Table inputbindings.FileTable
}

// ConfigFile is the daemon's config file, as the "freeze" command writes it.
// Writes are serialised by its lock (Req 34.4) and go through typed changes
// (Req 34.3).
type ConfigFile struct {
	path string
	mu   sync.Mutex
}

// NewConfigFile returns the config file at path; an empty path is a file that
// cannot be written.
func NewConfigFile(path string) *ConfigFile { return &ConfigFile{path: path} }

// Path returns the file's path.
func (f *ConfigFile) Path() string { return f.path }

// ConfigChange is one write to the config file. A nil field is left as it is.
type ConfigChange struct {
	// Policies replaces the policies section.
	Policies map[string]json.RawMessage
	// Layout replaces display.layout; an empty, non-nil map removes it.
	Layout map[string][]region.SliceConfig
	// Orientation replaces display.orientation, as a per-screen object.
	Orientation map[string]string
	// Reshaped lists screens whose orientation swaps their width and height:
	// their display.layout entries are removed, as they would not fit.
	Reshaped []string
	// Bindings replaces one panel's entry in the bindings section; other
	// panels' entries are kept.
	Bindings *PanelBindings
	// InputTiming replaces the gesture timing in the input section.
	InputTiming *consoleproto.InputTiming
}

// Apply makes the change in one write: it reads the file (an empty object if
// there is none), changes the keys, saves the old file as <config>.bak when
// it can, and rewrites the file in place. The daemon may write its own config
// file but not create files beside it (under the systemd unit /etc is
// read-only apart from that file), so there is no temp file and rename.
func (f *ConfigFile) Apply(c ConfigChange) error {
	if f == nil || f.path == "" {
		return errors.New("config path not configured")
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	existing, err := f.read()
	if err != nil {
		return err
	}
	if err := c.applyTo(existing); err != nil {
		return err
	}
	output, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}
	output = append(output, '\n')

	if _, statErr := os.Stat(f.path); statErr == nil {
		// A failed backup does not stop the write.
		_ = copyFile(f.path, f.path+".bak")
	}
	return writeInPlace(f.path, output)
}

func (f *ConfigFile) read() (map[string]json.RawMessage, error) {
	existing := map[string]json.RawMessage{}
	data, err := os.ReadFile(f.path)
	switch {
	case os.IsNotExist(err):
		return existing, nil
	case os.IsPermission(err):
		return nil, errors.New("cannot read config: permission denied")
	case err != nil:
		return nil, fmt.Errorf("cannot read config: %w", err)
	}
	if err := json.Unmarshal(data, &existing); err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}
	if existing == nil {
		existing = map[string]json.RawMessage{}
	}
	return existing, nil
}

func (c ConfigChange) applyTo(existing map[string]json.RawMessage) error {
	if c.Policies != nil {
		if err := setJSON(existing, keyPolicies, c.Policies); err != nil {
			return err
		}
	}
	if c.Bindings != nil {
		if err := setSubKey(existing, keyBindings, strings.ToLower(c.Bindings.Panel), c.Bindings.Table); err != nil {
			return err
		}
	}
	if t := c.InputTiming; t != nil {
		if err := setSubKey(existing, keyInput, keyLongPress, t.LongMS); err != nil {
			return err
		}
		if err := setSubKey(existing, keyInput, keyDoublePress, t.DoubleMS); err != nil {
			return err
		}
	}
	if c.Layout == nil && c.Orientation == nil {
		return nil
	}
	display := map[string]json.RawMessage{}
	if raw, ok := existing[keyDisplay]; ok {
		if err := json.Unmarshal(raw, &display); err != nil {
			return fmt.Errorf("cannot parse config display section: %w", err)
		}
	}
	if c.Layout != nil {
		if len(c.Layout) == 0 {
			delete(display, keyLayout)
		} else if err := setJSON(display, keyLayout, c.Layout); err != nil {
			return err
		}
	}
	if c.Orientation != nil {
		if err := setJSON(display, keyOrientation, c.Orientation); err != nil {
			return err
		}
		if err := dropLayouts(display, c.Reshaped); err != nil {
			return err
		}
	}
	return setJSON(existing, keyDisplay, display)
}

// dropLayouts removes the display.layout entries of the named screens.
func dropLayouts(display map[string]json.RawMessage, screens []string) error {
	raw, ok := display[keyLayout]
	if !ok || len(screens) == 0 {
		return nil
	}
	layout := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &layout); err != nil {
		return fmt.Errorf("cannot parse config display.layout: %w", err)
	}
	for _, name := range screens {
		for key := range layout {
			if strings.EqualFold(key, name) {
				delete(layout, key)
			}
		}
	}
	if len(layout) == 0 {
		delete(display, keyLayout)
		return nil
	}
	return setJSON(display, keyLayout, layout)
}

// setSubKey sets m[section][key] to v, keeping the section's other keys.
func setSubKey(m map[string]json.RawMessage, section, key string, v any) error {
	sub := map[string]json.RawMessage{}
	if raw, ok := m[section]; ok {
		if err := json.Unmarshal(raw, &sub); err != nil {
			return fmt.Errorf("cannot parse config %s section: %w", section, err)
		}
	}
	if err := setJSON(sub, key, v); err != nil {
		return err
	}
	return setJSON(m, section, sub)
}

func setJSON(m map[string]json.RawMessage, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("failed to serialize %s: %w", key, err)
	}
	m[key] = data
	return nil
}

func writeInPlace(path string, data []byte) error {
	fh, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		if os.IsPermission(err) {
			return errors.New("cannot write config: permission denied")
		}
		return fmt.Errorf("cannot write config: %w", err)
	}
	if _, err := fh.Write(data); err != nil {
		fh.Close()
		return fmt.Errorf("cannot write config: %w", err)
	}
	if err := fh.Sync(); err != nil {
		fh.Close()
		return fmt.Errorf("cannot write config: %w", err)
	}
	if err := fh.Close(); err != nil {
		return fmt.Errorf("cannot write config: %w", err)
	}
	return nil
}

// copyFile copies src to dst, creating or overwriting dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
