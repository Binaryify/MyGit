package main

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	loc "mygit/locales"
)

// TestBackToComparison keeps a comparison left for the commit a line's
// annotation opens, to go back to as it was, and for a change too, until
// the bar's closed or another comparison shows (#51).
func TestBackToComparison(t *testing.T) {
	defer func(on, unified bool) { prefs.Annotate, prefs.Unified = on, unified }(prefs.Annotate, prefs.Unified)
	prefs.Annotate, prefs.Unified = true, true
	tt := newTester(t)
	tt.click(t, "Start")
	if err := tt.ClickWith(ui.Cmd, "Write main"); err != nil {
		t.Fatal(err)
	}
	tt.settle()
	cmp := tt.a.detail
	if cmp.commit == nil || !comparing(cmp.commit) || cmp.diff == nil || cmp.notes == nil {
		t.Fatalf("comparison %+v, notes %+v", cmp.commit, cmp.notes)
	}
	// main.go's first line is Start's: its annotation shows Start.
	col, ok := tt.Find(loc.AnnotateTip())
	if !ok {
		t.Fatalf("no annotations; texts %q", tt.Texts())
	}
	rows, lh := annotatedRows(cmp.diff, []editor.DiffSide{editor.DiffNew, editor.DiffOld})
	tt.ClickAt(col.X+col.W/2, col.Y+float32(rows[0].top+lh/2))
	tt.settle()
	if c := tt.a.detail.commit; c == nil || c.Subject != "Start" || tt.a.compared == nil {
		t.Fatalf("shown %+v, kept %+v", c, tt.a.compared)
	}
	if !tt.HasText(cmp.commit.Subject) {
		t.Fatalf("no bar; texts %q", tt.Texts())
	}
	// Start alone is chosen in the history, as a click chooses it, not
	// the two commits ⌘-clicked to compare as well.
	if tt.a.logChosen.Len() != 1 || !tt.a.logChosen.Has(tt.a.detail.commit.Hash) {
		t.Fatalf("%d commits chosen", tt.a.logChosen.Len())
	}

	// Back, as it was left: its diff, scroll and annotations the same, no
	// commit of the history chosen.
	tt.click(t, loc.Back())
	d := tt.a.detail
	if d.commit == nil || d.commit.Hash != cmp.commit.Hash || d.diff != cmp.diff || d.notes != cmp.notes ||
		d.fileSel != cmp.fileSel || d.gen <= cmp.gen || tt.a.compared != nil {
		t.Fatalf("back to %+v, kept %+v", d.commit, tt.a.compared)
	}
	if tt.a.logSel != -1 || tt.a.logChosen.Len() != 0 || tt.HasText(loc.Back()) {
		t.Fatalf("chosen %d and %d; texts %q", tt.a.logSel, tt.a.logChosen.Len(), tt.Texts())
	}

	// A change chosen keeps it too, until the bar's closed.
	tt.click(t, "notes.txt")
	if tt.a.detail.change == nil || tt.a.compared == nil || !tt.HasText(cmp.commit.Subject) {
		t.Fatalf("change %+v, kept %+v", tt.a.detail.change, tt.a.compared)
	}
	tt.click(t, loc.Close())
	if tt.a.compared != nil || tt.HasText(loc.Back()) || tt.a.detail.change == nil {
		t.Fatalf("kept %+v; texts %q", tt.a.compared, tt.Texts())
	}

	// Another comparison drops the one kept: one at a time.
	start := tt.a.commits[3].Hash
	tt.a.showCompare("a", start, "")
	tt.settle()
	tt.click(t, "Merge the feature")
	if k := tt.a.compared; k == nil || k.commit.Subject != "a" {
		t.Fatalf("kept %+v", k)
	}
	tt.a.showCompare("b", start, "HEAD")
	tt.settle()
	if tt.a.compared != nil || tt.a.detail.commit.Subject != "b" {
		t.Fatalf("kept %+v, shown %+v", tt.a.compared, tt.a.detail.commit)
	}
}

// TestBackToComparisonLoads loads again what a comparison left loading,
// as its loads come for what showed in its place and are dropped.
func TestBackToComparisonLoads(t *testing.T) {
	tt := newTester(t)
	tt.a.showCompare("loading", tt.a.commits[3].Hash, "")
	tt.a.showCommitOf(tt.a.commits[0]) // before it loaded
	tt.settle()
	if k := tt.a.compared; k == nil || !k.loading {
		t.Fatalf("kept %+v", k)
	}
	tt.a.backToComparison()
	tt.settle()
	if d := tt.a.detail; d.loading || len(d.files) != 2 || d.diff == nil || d.commit.Subject != "loading" {
		t.Fatalf("back to %+v, files %d", d.commit, len(d.files))
	}

	// A picture, read again, as its loads may have been left too.
	tt.commitFiles(t, "Add the logo", map[string]string{"logo.png": pngOf(t, 40, 30, color.White)})
	tt.a.showCompare("logo", tt.a.commits[0].Hash+"^", tt.a.commits[0].Hash)
	tt.settle()
	if im := tt.a.detail.images; im == nil || im.new == nil {
		t.Fatalf("picture %+v", im)
	}
	tt.a.detail.images.new = nil // as though left before it was read
	tt.a.showCommitOf(tt.a.commits[1])
	tt.settle()
	tt.a.backToComparison()
	tt.settle()
	if im := tt.a.detail.images; im == nil || im.new == nil || tt.a.detail.commit.Subject != "logo" {
		t.Fatalf("picture %+v", im)
	}
}

// TestBackToComparisonSettings shows the comparison kept as the diff
// settings changed while it was left say: wrapped or not, its files one
// after another or not, and read again for a layout or whitespace mode.
func TestBackToComparisonSettings(t *testing.T) {
	defer func(all, wrap, unified bool) {
		prefs.CommitAll, prefs.Wrap, prefs.Unified = all, wrap, unified
	}(prefs.CommitAll, prefs.Wrap, prefs.Unified)
	prefs.CommitAll, prefs.Wrap, prefs.Unified = false, false, false
	tt := newTester(t)
	tt.a.showCompare("cmp", tt.a.commits[3].Hash, "HEAD")
	tt.settle()
	back := func() *detail {
		t.Helper()
		tt.a.showCommitOf(tt.a.commits[0])
		tt.settle()
		return tt.a.compared
	}
	// Wrapped since: its diff, the same, wrapped too.
	k := back()
	prefs.Wrap = true
	tt.a.backToComparison()
	tt.settle()
	if d := tt.a.detail; d.diff == nil || d.diff != k.diff || !d.diff.Wrap {
		t.Fatalf("diff %p, kept %p", d.diff, k.diff)
	}
	// One after another since, and back to one at a time.
	back()
	prefs.CommitAll = true
	tt.a.backToComparison()
	tt.settle()
	if d := tt.a.detail; len(d.files) != 2 || len(d.commitAll) != 2 {
		t.Fatalf("%d files, %d one after another", len(d.files), len(d.commitAll))
	}
	back()
	prefs.CommitAll = false
	tt.a.backToComparison()
	tt.settle()
	if d := tt.a.detail; d.diff == nil || d.commitAll != nil {
		t.Fatalf("diff %+v, %d one after another", d.diff, len(d.commitAll))
	}
	// Unified since, as the settings closing say: read again.
	back()
	prefs.Unified = true
	tt.a.reloadDiff()
	tt.settle()
	tt.a.backToComparison()
	tt.settle()
	if d := tt.a.detail; d.loading || d.diff == nil || d.diff.Layout != editor.DiffUnified || d.commit.Subject != "cmp" {
		t.Fatalf("diff %+v", d.diff)
	}
}
