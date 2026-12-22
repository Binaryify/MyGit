package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

// TestCommitHeaderCopy checks that the commit header's text can be selected
// and copied, and that its own menu offers the short hash and the subject.
func TestCommitHeaderCopy(t *testing.T) {
	tt := newTester(t)
	tt.commitFiles(t, "Subject line here", map[string]string{"a.txt": "alpha beta gamma\n"})
	tt.a.showCommit(0)
	tt.settle()
	cm := tt.a.detail.commit
	if cm == nil {
		t.Fatal("no commit detail")
	}
	hash := cm.Short()
	r, ok := tt.Find(hash)
	if !ok {
		t.Fatalf("no hash %q; texts %q", hash, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2

	// A double click selects the word, which Ctrl+C puts on the clipboard.
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != hash {
		t.Fatalf("double click copied %q, want %q", got, hash)
	}

	// The header's menu puts its own items before the editing ones.
	tt.RightClickAt(x, y)
	tt.Frame()
	menu := tt.Menu()
	for _, want := range []string{loc.CopyShortHash(), loc.CopyMessage(), "-", "Copy", "Select All"} {
		if !slices.Contains(menu, want) {
			t.Fatalf("menu %q has no %q", menu, want)
		}
	}
	tt.CloseMenu()
	tt.Frame()

	// A drag selects across paragraphs, which copy one per line.
	sy := r.Y - r.H - 2
	tt.Press(r.X+1, sy)
	tt.Move(r.X+r.W-1, sy)
	tt.Release(r.X+r.W-1, sy)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got == "" || !strings.HasPrefix(cm.Subject, strings.TrimSpace(got)) {
		t.Fatalf("dragged subject copied %q, want %q", got, cm.Subject)
	}

	// Select All takes the header's texts, and not the controls' labels.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	want := fmt.Sprintf("%s\n%s\n%s\n%s", cm.Subject, hash, cm.Author, cm.Time.Format("2006-01-02 15:04"))
	if got := tt.Clipboard(); got != want {
		t.Fatalf("Select All copied %q, want %q", got, want)
	}
}

// TestComparisonHeaderCopy checks that a comparison's header offers no short
// hash: it is of two revisions, and has none of its own.
func TestComparisonHeaderCopy(t *testing.T) {
	tt := newTester(t)
	tt.commitFiles(t, "First", map[string]string{"a.txt": "one\n"})
	tt.commitFiles(t, "Second", map[string]string{"a.txt": "two\n"})
	tt.a.showCompare("First and second", tt.a.commits[1].Hash, tt.a.commits[0].Hash)
	tt.settle()
	cm := tt.a.detail.commit
	if cm == nil || !comparing(cm) {
		t.Fatalf("no comparison: %+v", cm)
	}
	r, ok := tt.Find(cm.Subject)
	if !ok {
		t.Fatalf("no title %q; texts %q", cm.Subject, tt.Texts())
	}
	tt.RightClickAt(r.X+2, r.Y+r.H/2)
	tt.Frame()
	menu := tt.Menu()
	if slices.Contains(menu, loc.CopyShortHash()) {
		t.Fatalf("menu %q offers a short hash, %q", menu, cm.Short())
	}
	if !slices.Contains(menu, loc.CopyMessage()) {
		t.Fatalf("menu %q has no %q", menu, loc.CopyMessage())
	}
}
