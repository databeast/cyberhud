// Package modeid is the display-mode identifier, in a leaf package so the
// render plane (decorations, style) can name a mode without importing
// modeapi, which imports style. modeapi.ModeID is this type.
package modeid

import "strings"

// ID names a display mode, e.g. "clock" or "attract_matrix".
type ID string

// Normal is the ID lowercased and trimmed: the form mode-keyed state is
// stored under.
func (id ID) Normal() ID { return ID(strings.ToLower(strings.TrimSpace(string(id)))) }
