package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// inputReplies are the daemon's answers to the input panel's three queries.
func inputReplies() map[string][]string {
	return map[string][]string{
		"input list":     {`OK {"panel":"waveshare-1.3hat","inputs":[{"id":"UP","label":"Joystick up"},{"id":"OK","label":"Joystick press"}]}`},
		"input actions":  {`OK {"global":[{"target":"global:next","label":"Next mode"},{"target":"global:pause","label":"Pause / resume"}],"active":[{"target":"active:next_style","label":"Next style"}],"slots":[{"target":"modeAction[0]","label":"Current mode's action 1"}],"modes":[{"mode":"clock","title":"Clock","actions":[{"target":"clock:next_style","label":"Next style"}]},{"mode":"cpu","title":"CPU","actions":[{"target":"cpu:next_style","label":"Next style"}]},{"mode":"gpio-control","title":"GPIO Control","actions":[{"target":"gpio-control:toggle","label":"Toggle pin"},{"target":"gpio-control:next_style","label":"Next style"}]}]}`},
		"input bindings": {`OK {"panel":"waveshare-1.3hat","gestures":["press","long","double"],"bindings":[{"input":"OK","gesture":"press","target":"modeAction[0]"}]}`},
	}
}

func TestFetchInputBuildsOneRowPerInputAndOneCellPerGesture(t *testing.T) {
	v := fetchInput(&fakeFetcher{reply: inputReplies()})
	if v == nil {
		t.Fatal("no input view")
	}
	if v.Panel != "waveshare-1.3hat" || len(v.Rows) != 2 || len(v.Rows[1].Cells) != 3 {
		t.Fatalf("view = %+v", v)
	}
	if got := v.Rows[1].Cells[0]; got.Gesture != "press" || got.Target != "modeAction[0]" {
		t.Fatalf("OK press cell = %+v", got)
	}
	if got := v.Rows[0].Cells[0].Target; got != "" {
		t.Fatalf("unbound UP press = %q, want empty", got)
	}
	var labels []string
	nextStyle := 0
	for _, g := range v.Groups {
		labels = append(labels, g.Label)
		for _, o := range g.Options {
			if o.Label == "Next style" {
				nextStyle++
			}
		}
	}
	if !slices.Equal(labels, []string{"Global", "Current mode", "Current mode, by position", "GPIO Control"}) {
		t.Fatalf("target groups = %v", labels)
	}
	if nextStyle != 1 {
		t.Fatalf("Next style offered %d times, want once however many modes advertise it", nextStyle)
	}
	own := v.Groups[3].Options
	if len(own) != 1 || own[0].Target != "gpio-control:toggle" {
		t.Fatalf("GPIO Control group = %+v, want only its own toggle, bound to the mode", own)
	}
}

func TestFetchInputIsNilWhenThePanelHasNone(t *testing.T) {
	replies := inputReplies()
	replies["input list"] = []string{"ERR the running panel has no inputs"}
	if v := fetchInput(&fakeFetcher{reply: replies}); v != nil {
		t.Fatalf("view = %+v, want nil", v)
	}
}

func TestIndexRendersTheInputPanel(t *testing.T) {
	st := twoRegionState()
	st.Input = fetchInput(&fakeFetcher{reply: inputReplies()})
	srv := NewServer(&fakeFetcher{state: st})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	for _, want := range []string{"input bindings", `action="/input/bind"`, `value="modeAction[0]" selected`, "Joystick press", `action="/freeze/bindings"`} {
		if !strings.Contains(body, want) {
			t.Errorf("index lacks %q", want)
		}
	}
}

func TestModeCardsListTheirActions(t *testing.T) {
	st := twoRegionState()
	resp, err := responseOf(inputReplies()["input actions"])
	if err != nil {
		t.Fatal(err)
	}
	attachActions(st.Regions, resp)
	clock := st.Regions[0].Modes[0]
	if len(clock.Actions) != 1 || clock.Actions[0] != (ModeAction{ID: "next_style", Label: "Next style"}) {
		t.Fatalf("clock actions = %+v", clock.Actions)
	}
	if len(st.Regions[0].Modes[1].Actions) != 0 {
		t.Fatalf("dashboard got actions: %+v", st.Regions[0].Modes[1].Actions)
	}

	rec := httptest.NewRecorder()
	NewServer(&fakeFetcher{state: st}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	for _, want := range []string{`<code class="mode-action-id">next_style</code>`, "This mode has no actions to bind."} {
		if !strings.Contains(body, want) {
			t.Errorf("index lacks %q", want)
		}
	}
}

func TestOptionsAreGroupedIntoTabs(t *testing.T) {
	m := ModeRef{ID: "clock", Options: []Option{
		{Key: "substyle", Type: "string"},
		{Key: "show_seconds", Type: "bool", Default: "true"},
		{Key: "border_enabled", Type: "string", Default: "auto", Group: "Border"},
		{Key: "border_theme", Type: "string", Group: "Border"},
		{Key: "wallpaper_type", Type: "string", Group: "Wallpaper"},
	}}
	var got []string
	for _, g := range m.FieldGroups() {
		got = append(got, fmt.Sprintf("%s:%d", g.Name, len(g.Fields)))
	}
	if want := []string{"Options:2", "Border:2", "Wallpaper:1"}; !slices.Equal(got, want) {
		t.Fatalf("groups = %v, want %v", got, want)
	}
	if (&ModeRef{}).FieldGroups() != nil {
		t.Fatal("a mode with no options has tabs")
	}

	st := twoRegionState()
	st.Regions[0].Modes[0].Options = m.Options
	rec := httptest.NewRecorder()
	NewServer(&fakeFetcher{state: st}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	for _, want := range []string{`class="opt-tab active" data-tab="Options"`, `data-tab="Border"`, `<legend class="opt-tab-legend">Wallpaper</legend>`} {
		if !strings.Contains(body, want) {
			t.Errorf("index lacks %q", want)
		}
	}
	// All tabs stay in the one form, so a single apply sends any change.
	if n := strings.Count(body, `<input type="hidden" name="mode" value="clock">`); n != 1 {
		t.Errorf("clock has %d option forms, want 1", n)
	}
}

func postBind(t *testing.T, f *fakeFetcher, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/input/bind", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	NewServer(f).ServeHTTP(rec, req)
	return rec
}

func TestInputBindSendsBindUnbindOrNothing(t *testing.T) {
	for _, tc := range []struct {
		name         string
		target, orig string
		want         []string
	}{
		{"bind", "global:pause", "", []string{"input bind OK long global:pause"}},
		{"rebind", "global:next", "global:pause", []string{"input bind OK long global:next"}},
		{"unbind", "", "global:pause", []string{"input unbind OK long"}},
		{"unchanged", "global:pause", "global:pause", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeFetcher{}
			rec := postBind(t, f, url.Values{"input": {"OK"}, "gesture": {"long"}, "target": {tc.target}, "orig": {tc.orig}})
			if rec.Code != http.StatusSeeOther {
				t.Fatalf("status = %d", rec.Code)
			}
			if !slices.Equal(f.sent, tc.want) {
				t.Fatalf("sent %v, want %v", f.sent, tc.want)
			}
		})
	}
}

func TestInputBindRejectsSpacesInFields(t *testing.T) {
	f := &fakeFetcher{}
	postBind(t, f, url.Values{"input": {"OK"}, "gesture": {"long"}, "target": {"global:pause ; freeze all"}})
	if len(f.sent) != 0 {
		t.Fatalf("sent %v for a target with spaces", f.sent)
	}
}

func TestFreezeBindingsSendsTheCommand(t *testing.T) {
	f := &fakeFetcher{}
	req := httptest.NewRequest(http.MethodPost, "/freeze/bindings", nil)
	rec := httptest.NewRecorder()
	NewServer(f).ServeHTTP(rec, req)
	if !slices.Equal(f.sent, []string{"freeze bindings"}) {
		t.Fatalf("sent %v", f.sent)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "notice=") {
		t.Fatalf("no confirmation notice: %q", loc)
	}
}
