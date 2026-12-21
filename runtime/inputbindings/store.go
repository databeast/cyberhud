package inputbindings

import (
	"sync"

	"github.com/databeast/cyberhud/hardware/input"
)

// Store is the running panel's live bindings. The dispatcher reads it on the
// render goroutine, and the console changes it; every change re-arms the
// recognizer so it waits only where more than one gesture is bound.
type Store struct {
	panel  string
	inputs []input.Input

	mu    sync.RWMutex
	table Table
	arm   func(input.Armed)
}

// NewStore returns the store for panel, whose inputs are inputs, holding
// table. arm, which may be nil, is called with the bound gestures now and
// after every change.
func NewStore(panel string, inputs []input.Input, table Table, arm func(input.Armed)) *Store {
	s := &Store{
		panel:  panel,
		inputs: append([]input.Input(nil), inputs...),
		table:  table.Clone(),
		arm:    arm,
	}
	s.rearm(s.table)
	return s
}

// Panel is the name of the panel the bindings are for.
func (s *Store) Panel() string { return s.panel }

// Inputs is the panel's inputs.
func (s *Store) Inputs() []input.Input { return append([]input.Input(nil), s.inputs...) }

// Lookup is the target bound to gesture g, if any.
func (s *Store) Lookup(g input.Gesture) (Target, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.table[Key{Input: g.Input, Gesture: g.Kind}]
	return t, ok
}

// Table is a copy of the live bindings.
func (s *Store) Table() Table {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.table.Clone()
}

// Set binds k to t, after Validate.
func (s *Store) Set(k Key, t Target) error {
	k.Input = k.Input.Normal()
	if err := Validate(s.inputs, k, t); err != nil {
		return err
	}
	s.update(func(tb Table) { tb[k] = t })
	return nil
}

// Unset removes the binding of k, reporting whether there was one.
func (s *Store) Unset(k Key) bool {
	k.Input = k.Input.Normal()
	found := false
	s.update(func(tb Table) {
		_, found = tb[k]
		delete(tb, k)
	})
	return found
}

// Replace swaps in table wholesale.
func (s *Store) Replace(table Table) {
	s.update(func(tb Table) {
		clear(tb)
		for k, v := range table {
			tb[k] = v
		}
	})
}

func (s *Store) update(f func(Table)) {
	s.mu.Lock()
	f(s.table)
	snapshot := s.table.Clone()
	s.mu.Unlock()
	s.rearm(snapshot)
}

func (s *Store) rearm(t Table) {
	if s.arm != nil {
		s.arm(t.Armed())
	}
}
