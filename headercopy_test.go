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
