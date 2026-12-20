package main

import (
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
		"input actions":  {`OK {"global":[{"target":"global:next","label":"Next mode"},{"target":"global:pause","label":"Pause / resume"}],"slots":[{"target":"modeAction[0]","label":"Active mode's action 1"}],"modes":[{"mode":"clock","title":"Clock","actions":[{"target":"clock:next_style","label":"Next style"}]}]}`},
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
	for _, g := range v.Groups {
		labels = append(labels, g.Label)
	}
	if !slices.Equal(labels, []string{"Global", "Active mode", "Clock"}) {
		t.Fatalf("target groups = %v", labels)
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
