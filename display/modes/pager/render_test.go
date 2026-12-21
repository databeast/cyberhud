package pager

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

func TestPageRenderUsesElapsedTimeAndHoldsWhenCaughtUp(t *testing.T) {
	clock := frameclock.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	oldPolicy := GetPolicy()
	defer SetPolicy(oldPolicy)

	pol := DefaultPolicy()
	pol.LineTime = time.Millisecond
	pol.FadeOut = 0
	pol.FadeIn = 0
	pol.MaxWait = 2 * time.Second
	SetPolicy(pol)

	hints := textlayout.TextHints{PixelWidth: 128, PixelHeight: 32, Capability: panelcap.MonoSlow}
	layout := source.ComputeLayout(style.NewStyleContext(hints, style.NoDecor()))
	if layout.VisibleRows <= 0 || layout.VisibleColumns <= 0 {
		t.Fatal("test panel has no usable text area")
	}

	i := &instance{}
	i.SetRegionClock(clock)
	i.SetPanelHints(hints)
	i.Activate()
	defer i.Deactivate()
	pol.Source = "/unused"
	SetPolicy(pol)

	_, buf, _, page := source.ActiveStateSnapshot()
	buf.Ingest([]byte(strings.Repeat("first\n", layout.VisibleRows)))
	i.BuildView()
	for n := 0; n < 3; n++ {
		clock.Advance(time.Second)
		i.BuildView()
	}
	if page.Phase() != source.PhaseFadeOut {
		t.Fatalf("phase after 3s = %v, want fade out", page.Phase())
	}

	for n := 0; n < 2; n++ {
		clock.Advance(time.Second)
		i.BuildView()
	}
	if page.Phase() != source.PhaseIdle || len(page.CurrentPage()) != layout.VisibleRows {
		t.Fatalf("page did not settle: phase %v, lines %q", page.Phase(), page.CurrentPage())
	}
	clock.Advance(10 * time.Second)
	i.BuildView()
	if page.Phase() != source.PhaseIdle {
		t.Fatalf("phase with no unread lines = %v, want idle", page.Phase())
	}

	buf.Ingest([]byte(strings.Repeat("second\n", layout.VisibleRows)))
	for n := 0; n < 5; n++ {
		clock.Advance(time.Second)
		i.BuildView()
	}
	if got, want := page.CurrentPage(), strings.Fields(strings.Repeat("second ", layout.VisibleRows)); !reflect.DeepEqual(got, want) {
		t.Fatalf("second page = %q, want %q", got, want)
	}
}
