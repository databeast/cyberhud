package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestParseScreensAndPresets(t *testing.T) {
	screens := parseScreens([]string{"OK", "  screen=main w=480 h=800", "  screen=left-aux w=128 h=64"})
	if len(screens) != 2 || screens[0] != (Screen{Name: "main", W: 480, H: 800}) || screens[1].Name != "left-aux" {
		t.Errorf("parseScreens = %+v", screens)
	}
	presets := parsePresets([]string{"OK", "  preset=2-horizontal", "  preset=4-cross"})
	if len(presets) != 2 || presets[0] != "2-horizontal" || presets[1] != "4-cross" {
		t.Errorf("parsePresets = %v", presets)
	}
}

func TestParseStatusAlias(t *testing.T) {
	regions := parseStatus([]string{"OK", `  region=main.1 name="main.1" alias=side mode= modes=clock`})
	if len(regions) != 1 || regions[0].ID != "main.1" || regions[0].Alias != "side" || regions[0].Current != "" {
		t.Errorf("parseStatus = %+v", regions)
	}
}

func layoutState() *State {
	st := twoRegionState()
	st.Screens = []Screen{{Name: "main", W: 240, H: 240}}
	st.Presets = []string{"2-horizontal", "4-cross"}
	return st
}

func TestLayoutControlsRendered(t *testing.T) {
	srv := NewServer(&fakeFetcher{state: layoutState()})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	for _, want := range []string{`action="/layout"`, `name="screen" value="main"`, `<option value="4-cross">`, `action="/freeze/layout"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
	}
}

func TestLayoutControlsHiddenWithoutScreens(t *testing.T) {
	srv := NewServer(&fakeFetcher{state: twoRegionState()})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Contains(rec.Body.String(), `action="/layout"`) {
		t.Error("layout controls shown without screens or presets")
	}
}

func TestLayoutApplySendsCommand(t *testing.T) {
	ff := &fakeFetcher{state: layoutState()}
	srv := NewServer(ff)
	form := url.Values{"screen": {"main"}, "preset": {"4-cross"}}
	req := httptest.NewRequest(http.MethodPost, "/layout", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Errorf("got %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if len(ff.sent) != 1 || ff.sent[0] != "display layout main 4-cross" {
		t.Errorf("sent = %v", ff.sent)
	}
}

func TestLayoutApplyRejectsMissingOrSpacedValues(t *testing.T) {
	for _, form := range []url.Values{
		{"screen": {"main"}},
		{"preset": {"4-cross"}},
		{"screen": {"main"}, "preset": {"4-cross ; freeze"}},
	} {
		ff := &fakeFetcher{state: layoutState()}
		srv := NewServer(ff)
		req := httptest.NewRequest(http.MethodPost, "/layout", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if len(ff.sent) != 0 {
			t.Errorf("form %v: sent %v, want nothing", form, ff.sent)
		}
		if !strings.HasPrefix(rec.Header().Get("Location"), "/?notice=") {
			t.Errorf("form %v: want a notice redirect", form)
		}
	}
}

func TestFreezeLayout(t *testing.T) {
	ff := &fakeFetcher{state: layoutState(), reply: map[string][]string{"freeze layout": {"OK"}}}
	srv := NewServer(ff)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/freeze/layout", nil))
	if len(ff.sent) != 1 || ff.sent[0] != "freeze layout" {
		t.Fatalf("sent = %v", ff.sent)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, url.QueryEscape("layout saved to config")) {
		t.Errorf("got %q", loc)
	}
}
