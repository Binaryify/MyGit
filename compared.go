package main

import (
	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

// A comparison left for something else is kept to come back to, as IDEA
// keeps its comparison open while the log shows other commits (#51): the
// commit a line's annotation opens, another commit or a change no longer
// drop it, and a bar over what shows in its place goes back to it.

// setDetail shows d at the bottom of the window, keeping the comparison it
// takes the place of. A comparison shown drops the one kept: one at a time.
func (a *app) setDetail(d detail) {
	switch {
	case d.commit != nil && comparing(d.commit):
		a.compared = nil
	case a.detail.commit != nil && comparing(a.detail.commit):
		kept := a.detail
		a.compared = &kept
	}
	a.detail = d
}

// backToComparison shows the comparison kept again as it was left: the
// same file, scrolled where it was, as the diff settings changed since
// say.
func (a *app) backToComparison() {
	if a.compared == nil || a.leaving(a.backToComparison) {
		return
	}
	d := *a.compared
	// Past the gens of what showed meanwhile, whose loads may come still.
	// Its own loads, which leaving it cut short, run again.
	d.gen = a.detail.gen + 1
	a.compared, a.detail = nil, d
	a.logSel, a.stagedSel, a.unstagedSel, a.stashSel = -1, -1, -1, -1
	a.logChosen.Clear()
	switch {
	case d.loading: // or to read again, as reloadDiff says
		a.reloadDiff()
	case prefs.CommitAll != (d.commitAll != nil): // its files one after another, or not, since
		a.commitAllChanged()
	case d.images != nil: // the pictures, read again
		f := d.files[d.fileSel]
		a.loadImages(a.commitSides(f.OldName, f.NewName))
	}
	for _, diff := range a.shownDiffs() {
		diff.Wrap = prefs.Wrap
	}
}

// comparedBar names the comparison kept, a pull request's too, over what
// shows in its place, with buttons going back to it and closing it.
func (a *app) comparedBar(c *ui.Context) {
	k := a.compared
	if k == nil {
		return
	}
	ui.Row(c).Padding(4, 12).Gap(8).AlignItems(ui.Center).Background(c.Theme().Accent.Alpha(0.1)).Children(func() {
		ui.Text(c, k.commit.Subject).SingleLine().Grow(1).Basis(0)
		if ui.Button(c, loc.Back()).Clicked() {
			a.backToComparison()
		}
		if iconButton(c, "x", loc.Close()) {
			a.compared = nil
		}
	})
}
