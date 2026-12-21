package input_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
)

// step is one scripted event: an edge on the input at ms, or (expire) a
// deadline check at ms.
type step struct {
	ms     int
	down   bool
	expire bool
}

func down(ms int) step   { return step{ms: ms, down: true} }
func up(ms int) step     { return step{ms: ms} }
func expire(ms int) step { return step{ms: ms, expire: true} }

// play runs steps on input OK against a recognizer armed with kinds, and
// returns every gesture kind reported, in order.
func play(kinds []input.Kind, steps ...step) []input.Kind {
	r := input.NewRecognizer(input.Timing{Long: 600 * time.Millisecond, Double: 300 * time.Millisecond})
	r.Arm(input.Armed{input.OK: kinds})
	t0 := time.Unix(1000, 0)
	var out []input.Kind
	for _, s := range steps {
		at := t0.Add(time.Duration(s.ms) * time.Millisecond)
		var gs []input.Gesture
		if s.expire {
			gs = r.Expire(at)
		} else {
			gs = r.Edge(input.Edge{Input: input.OK, Down: s.down, At: at})
		}
		for _, g := range gs {
			out = append(out, g.Kind)
		}
	}
	return out
}

func TestRecognizerGestureTable(t *testing.T) {
	press := []input.Kind{input.Press}
	pressLong := []input.Kind{input.Press, input.LongPress}
	pressDouble := []input.Kind{input.Press, input.DoublePress}
	all := input.Kinds()
	for _, tc := range []struct {
		name  string
		kinds []input.Kind
		steps []step
		want  []input.Kind
	}{
		{"press only fires on the down edge", press, []step{down(0)}, []input.Kind{input.Press}},
		{"press only reports nothing on release", press, []step{down(0), up(50)}, []input.Kind{input.Press}},
		{"short press with long bound fires on release", pressLong, []step{down(0), expire(100), up(200)}, []input.Kind{input.Press}},
		{"long hold fires long, release reports nothing", pressLong, []step{down(0), expire(600), up(900)}, []input.Kind{input.LongPress}},
		{"long not due before the threshold", pressLong, []step{down(0), expire(599)}, nil},
		{"lone press with double bound waits out the window", pressDouble, []step{down(0), up(50), expire(349)}, nil},
		{"lone press with double bound fires when the window closes", pressDouble, []step{down(0), up(50), expire(350)}, []input.Kind{input.Press}},
		{"second press inside the window is a double", pressDouble, []step{down(0), up(50), down(200), up(250), expire(1000)}, []input.Kind{input.DoublePress}},
		{"all bound: hold is long", all, []step{down(0), expire(600), up(700), expire(1500)}, []input.Kind{input.LongPress}},
		{"all bound: double", all, []step{down(0), up(50), down(100), up(150)}, []input.Kind{input.DoublePress}},
		{"long only: short press reports nothing", []input.Kind{input.LongPress}, []step{down(0), up(100), expire(1000)}, nil},
		{"double only: single press reports nothing", []input.Kind{input.DoublePress}, []step{down(0), up(50), expire(1000)}, nil},
		{"repeated down edges count once", press, []step{down(0), down(10)}, []input.Kind{input.Press}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := play(tc.kinds, tc.steps...); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("gestures = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRecognizerIgnoresUnarmedInputs(t *testing.T) {
	r := input.NewRecognizer(input.Timing{})
	r.Arm(input.Armed{input.OK: {input.Press}})
	if gs := r.Edge(input.Edge{Input: input.But1, Down: true, At: time.Now()}); len(gs) != 0 {
		t.Fatalf("unarmed input reported %v", gs)
	}
}

func TestRecognizerRearmDropsGestureInProgress(t *testing.T) {
	r := input.NewRecognizer(input.Timing{Long: 600 * time.Millisecond})
	r.Arm(input.Armed{input.OK: {input.Press, input.LongPress}})
	t0 := time.Unix(1000, 0)
	r.Edge(input.Edge{Input: input.OK, Down: true, At: t0})
	if _, ok := r.NextDeadline(); !ok {
		t.Fatal("no long-press deadline while held")
	}
	r.Arm(input.Armed{input.OK: {input.Press, input.LongPress}})
	if _, ok := r.NextDeadline(); ok {
		t.Fatal("re-arming kept a deadline from before")
	}
	if gs := r.Expire(t0.Add(time.Second)); len(gs) != 0 {
		t.Fatalf("re-arming kept a gesture in progress: %v", gs)
	}
}

func TestTimingNormalFillsDefaults(t *testing.T) {
	got := input.Timing{Long: -1}.Normal()
	if got.Long != input.DefaultLong || got.Double != input.DefaultDouble {
		t.Fatalf("Normal = %+v", got)
	}
}
