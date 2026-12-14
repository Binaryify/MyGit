package main

import (
	"image/png"
	"os"
	"slices"
	"testing"

	loc "mygit/locales"
)

// The toolbar's buttons kept: all while not set, those unknown left out,
// and none shown staying none as the file is read again (#64).
func TestToolbarSetting(t *testing.T) {
	var s settings
	if got := s.toolbar(); !slices.Equal(got, []string{"fetch", "pull", "pullMerge", "push", "refresh"}) {
		t.Fatalf("default %q", got)
	}
	s.read([]byte(`{"toolbar":["push","gone","fetch"]}`))
	if got := s.toolbar(); !slices.Equal(got, []string{"push", "fetch"}) {
		t.Fatalf("set %q", got)
	}
	var none settings
	none.read([]byte(`{"toolbar":[]}`))
	if got := none.toolbar(); len(got) != 0 {
		t.Fatalf("none shown %q", got)
	}
}

// The toolbar shows the buttons the settings choose, in their order; the
// settings show, move and hide them, and bring the default back (#64).
func TestCustomToolbar(t *testing.T) {
	old := prefs.Toolbar
	defer func() { prefs.Toolbar = old }()
	prefs.Toolbar = []string{"refresh", "push"}
	tt := newTester(t)
	tt.settle()
	texts := tt.Texts()
	refresh, push := slices.Index(texts, loc.Refresh()), slices.Index(texts, loc.PushMenu())
	if refresh < 0 || push < refresh || slices.Contains(texts, loc.PullMerge()) || slices.Contains(texts, loc.Fetch()+" ▾") {
		t.Fatalf("texts %q", texts)
	}

	tt.SetSize(1200, 2000) // the settings whole, none of them scrolled away
	tt.a.settings.open = true
	tt.Frame()
	tt.click(t, loc.PullMerge())
	if !slices.Equal(prefs.Toolbar, []string{"refresh", "push", "pullMerge"}) {
		t.Fatalf("shown %q", prefs.Toolbar)
	}
	tt.click(t, loc.MoveUp(loc.PushMenu()))
	if !slices.Equal(prefs.Toolbar, []string{"push", "refresh", "pullMerge"}) {
		t.Fatalf("moved %q", prefs.Toolbar)
	}
	tt.click(t, loc.Refresh())
	if !slices.Equal(prefs.Toolbar, []string{"push", "pullMerge"}) {
		t.Fatalf("hidden %q", prefs.Toolbar)
	}
	if out := os.Getenv("MYGIT_DUMP"); out != "" {
		f, _ := os.Create(out + "/toolbar-setting.png")
		png.Encode(f, tt.Image())
		f.Close()
	}
	tt.click(t, loc.ToolbarDefault())
	if prefs.Toolbar != nil {
		t.Fatalf("default %q", prefs.Toolbar)
	}
}
