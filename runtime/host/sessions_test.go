package host

import (
	"testing"
	"time"
)

func TestSessionIdleAndAge(t *testing.T) {
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	s := Session{Since: now.Add(-time.Hour), LastInput: now.Add(-time.Minute)}
	if d, ok := s.Idle(now); !ok || d != time.Minute {
		t.Errorf("Idle = %v, %v; want 1m, true", d, ok)
	}
	if d, ok := s.Age(now); !ok || d != time.Hour {
		t.Errorf("Age = %v, %v; want 1h, true", d, ok)
	}
	if _, ok := (Session{}).Idle(now); ok {
		t.Error("a session with no last input should have no idle time")
	}
	if _, ok := (Session{}).Age(now); ok {
		t.Error("a session with no start should have no age")
	}
	future := Session{LastInput: now.Add(time.Hour)}
	if d, _ := future.Idle(now); d != 0 {
		t.Errorf("Idle of a clock-skewed session = %v, want 0", d)
	}
}

func TestSortSessionsOldestFirstThenByID(t *testing.T) {
	base := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	got := []Session{
		{ID: "b", Since: base},
		{ID: "c", Since: base.Add(-time.Hour)},
		{ID: "a", Since: base},
	}
	sortSessions(got)
	for i, want := range []SessionID{"c", "a", "b"} {
		if got[i].ID != want {
			t.Fatalf("order = %v, want c a b", got)
		}
	}
}
