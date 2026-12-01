package main

import (
	"testing"

	loc "mygit/locales"
)

// TestBlameCommitFile shows the blame of a commit's file over the commit,
// which closing it shows again, and blames a comparison's file where its
// diff has it: the newer side, the working tree's file too, or for a file
// deleted, the older side; not the comparison's range.
func TestBlameCommitFile(t *testing.T) {
	defer func(hidden bool) { prefs.SidebarHidden = hidden }(prefs.SidebarHidden)
	prefs.SidebarHidden = true // the changes' main.go, blamed in the working tree anyway, out of the way
	tt := newTester(t)
	blameOf := func(name string) *blame {
		t.Helper()
		if err := tt.RightClick(name); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(loc.Blame()); err != nil {
			t.Fatalf("%v; menu %q", err, tt.Menu())
		}
		tt.settle()
		b := tt.a.detail.blame
		if b == nil || !tt.HasText(loc.BlameHint()) {
			t.Fatalf("no blame of %s shown: %v; texts %q", name, tt.a.errMsg, tt.Texts())
		}
		return b
	}
	tt.click(t, "Write main")
	b := blameOf("main.go")
	if b.rev != tt.a.detail.commit.Hash || len(b.lines) != 3 || b.lines[0].Summary != "Start" || b.lines[2].Summary != "Write main" {
		t.Fatalf("blamed at %q: %+v", b.rev, b.lines)
	}
	tt.click(t, loc.Close())
	if c := tt.a.detail.commit; tt.a.detail.blame != nil || c == nil || c.Subject != "Write main" || tt.HasText(loc.BlameHint()) {
		t.Fatalf("closed to %+v; texts %q", c, tt.Texts())
	}

	// Start against the working tree, where main.go has two lines more.
	tt.write(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n\nfunc extra() {}\n"})
	tt.a.refresh()
	tt.settle()
	start := tt.a.commits[3].Hash
	tt.a.showCompare("work", start, "")
	tt.settle()
	b = blameOf("main.go")
	if b.rev != "WORKTREE" || len(b.lines) != 5 || b.lines[0].Summary != "Start" || b.lines[2].Summary != "Write main" ||
		!b.lines[4].NotCommitted() {
		t.Fatalf("blamed at %q: %+v", b.rev, b.lines)
	}
	tt.click(t, loc.Close())

	// Start against HEAD: at HEAD.
	tt.a.showCompare("two", start, "HEAD")
	tt.settle()
	if b = blameOf("main.go"); b.rev != "HEAD" || len(b.lines) != 3 {
		t.Fatalf("blamed at %q: %+v", b.rev, b.lines)
	}
	tt.click(t, loc.Close())

	// HEAD against Start, which hasn't feature.go: at HEAD, where it was.
	tt.a.showCompare("deleted", "HEAD", start)
	tt.settle()
	if b = blameOf("feature.go"); b.rev != "HEAD" || len(b.lines) != 3 || b.lines[0].Summary != "Add the feature" {
		t.Fatalf("blamed at %q: %+v", b.rev, b.lines)
	}
}
