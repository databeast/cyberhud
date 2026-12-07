package source

import "fmt"

// Resolve builds the frame for the code at index (taken modulo the number of
// codes). It reads the host for auto kinds, so the caller caches the result
// rather than resolving every frame.
func Resolve(p Policy, index int) Snapshot {
	n := len(p.Codes)
	if n == 0 {
		return Snapshot{Notice: []string{"no codes"}, Signature: "empty"}
	}
	index = ((index % n) + n) % n
	c := p.Codes[index]
	snap := Snapshot{Label: c.Label, Kind: c.Kind, Index: index, Count: n}

	spec, ok := LookupKind(c.Kind)
	if !ok {
		snap.Notice = []string{string(c.Label), "bad kind"}
	} else if payload, err := spec.Build(c.Fields); err != nil {
		snap.Notice = []string{string(c.Label), err.Error()}
	} else if m, err := Encode(payload, p.ECLevel); err != nil {
		snap.Notice = []string{string(c.Label), err.Error()}
	} else {
		snap.Matrix = m
		snap.Signature = fmt.Sprintf("%d/%d|%s|%s|%s", index, n, c.Label, p.ECLevel, payload)
		return snap
	}
	snap.Signature = fmt.Sprintf("%d/%d|!|%v", index, n, snap.Notice)
	return snap
}
