package main

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"mygit/internal/git"
	"mygit/internal/graph"
	loc "mygit/locales"
)

const (
	laneWidth = 14
	maxLanes  = 24 // wider graphs are cut, so the subjects keep their room
)

// laneColors color the graph's lanes in turn.
var laneColors = []ui.Color{
	ui.RGB(66, 133, 244), ui.RGB(52, 168, 83), ui.RGB(234, 67, 53), ui.RGB(251, 188, 4),
	ui.RGB(171, 71, 188), ui.RGB(0, 172, 193), ui.RGB(255, 112, 67), ui.RGB(124, 179, 66),
}

func laneColor(i int) ui.Color { return laneColors[i%len(laneColors)] }

// unpushedColor draws the commits the upstream hasn't yet.
var unpushedColor = ui.RGB(245, 130, 32)

// logView is the history: a row per commit, with its graph, and above it
// the search. It is the current branch's, unless a branch's or a tag's
// menu chose its history, which a banner tells.
func (a *app) logView(c *ui.Context) {
	t := c.Theme()
	a.updateMatches()
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(6, 12).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Text(c, loc.History()).Bold().TextColor(t.TextMuted)
			count := loc.CommitCount(len(a.commits))
			if a.searching() {
				count = loc.CommitsMatching(len(a.matches), len(a.commits))
			}
			ui.Text(c, count).TextColor(t.TextMuted)
			if a.loading {
				ui.Spinner(c).Size(12, 12)
			}
			ui.Box(c).Grow(1)
			a.historyBranches(c)
			a.historyColumns(c)
			a.searchField(c)
		})
		if a.scope.Ref != "HEAD" && a.scope.Ref != "" { // all of them says so above
			a.scopeBanner(c, loc.RefOnly(a.scope.Ref), loc.BackToCurrentBranch(), git.Scope{Ref: "HEAD", Path: a.scope.Path})
		}
		if a.scope.Path != "" {
			a.scopeBanner(c, loc.PathOnly(a.scope.Path), loc.ShowAll(), git.Scope{Ref: a.scope.Ref})
		}
		lanes := 0
		if !a.searching() {
			lanes = a.visibleLanes()
		}
		a.logList.Reorder = nil
		if a.canReorderLog() {
			a.logList.Reorder = a.reorderLog
		}
		l := ui.List(c.Key("log"), &a.logList, a.logCount(), func(i int) {
			ci := a.commitAt(i)
			cm := &a.commits[ci]
			a.logRow(c, cm, &a.rows[ci], lanes, i == a.logSel || a.logChosen.Has(cm.Hash))
		}).Grow(1).Basis(0)
		if l.Changed() && a.logSel >= 0 && a.logSel < a.logCount() {
			a.stagedSel, a.unstagedSel = -1, -1
			if !a.compareChosen() {
				a.showCommit(a.commitAt(a.logSel))
			}
		}
	})
	c.OnShortcut(ui.Cmd, ui.KeyF, func() { a.searchBox.Focus() })
	c.OnShortcut(0, ui.KeyF2, func() {
		if a.logSel >= 0 && a.logSel < a.logCount() {
			a.planReword(a.commits[a.commitAt(a.logSel)])
		}
	})
}

// scopeBanner tells the history is narrowed, with a button widening it to
// wider.
func (a *app) scopeBanner(c *ui.Context, text, button string, wider git.Scope) {
	ui.Row(c).Padding(4, 12).Gap(8).AlignItems(ui.Center).Background(c.Theme().Accent.Alpha(0.1)).Children(func() {
		ui.Text(c, text).Grow(1)
		if ui.Button(c, button).Clicked() {
			a.setScope(wider)
		}
	})
}

func (a *app) setScope(s git.Scope) {
	if s != a.scope {
		a.scope = s
		a.loadLog()
	}
}

func (a *app) searching() bool { return strings.TrimSpace(a.search) != "" }

// logCount and commitAt map the list's rows to commits: all of them, or
// those matching the search.
func (a *app) logCount() int {
	if a.searching() {
		return len(a.matches)
	}
	return len(a.commits)
}

func (a *app) commitAt(row int) int {
	if a.searching() {
		return a.matches[row]
	}
	return row
}

// updateMatches finds the commits matching the search: their subjects or
// authors containing it, or their hashes starting with it, ignoring case.
// Commits loaded since the last search are searched on their own.
func (a *app) updateMatches() {
	q := strings.ToLower(strings.TrimSpace(a.search))
	if q != a.searchFor || a.searched > len(a.commits) {
		a.searchFor, a.searched, a.matches = q, 0, a.matches[:0]
	}
	if q == "" {
		return
	}
	for i := a.searched; i < len(a.commits); i++ {
		cm := &a.commits[i]
		if strings.HasPrefix(cm.Hash, q) || strings.Contains(strings.ToLower(cm.Subject), q) ||
			strings.Contains(strings.ToLower(cm.Author), q) {
			a.matches = append(a.matches, i)
		}
	}
	a.searched = len(a.commits)
}

// visibleLanes is the widest graph of the rows in view, which the graph
// column takes, so the subjects line up without the room a branch far
// away would take.
func (a *app) visibleLanes() int {
	first, last := a.logList.Visible()
	if last < first {
		first, last = 0, 50 // nothing shown yet
	}
	lanes := 1
	for i := max(first, 0); i <= min(last, len(a.rows)-1); i++ {
		lanes = max(lanes, a.rows[i].Width)
	}
	return min(lanes, maxLanes)
}

func (a *app) logRow(c *ui.Context, cm *git.Commit, row *graph.Row, lanes int, chosen bool) {
	t := c.Theme()
	head := false
	for _, ref := range cm.Refs {
		if ref == "HEAD" {
			head = true
		}
	}
	muted := t.TextMuted
	if chosen { // on the accent, muted text would hardly show
		muted = t.AccentText.Alpha(0.8)
	}
	refs := func() {
		for _, ref := range cm.Refs {
			if ref == "HEAD" {
				continue
			}
			name, tag := refLabel(ref)
			if tag && prefs.HideHistoryTags || !tag && prefs.HideHistoryBranches {
				continue
			}
			b := ui.Badge(c, name)
			if tag {
				b.Background(ui.RGB(251, 188, 4).Alpha(0.25))
			}
		}
	}
	hash := func() {
		if prefs.HistoryHash {
			ui.Text(c, cm.Short()).Font("monospace").FontSize(11).TextColor(muted).Width(56).Tooltip(cm.Hash)
		}
	}
	ui.Row(c).Height(rowHeight).PaddingX(4).Gap(6).AlignItems(ui.Center).ContextMenu(func(m *ui.Menu) {
		a.commitMenu(m, *cm)
	}).Children(func() {
		if lanes > 0 {
			unpushed := a.unpushed[cm.Hash]
			g := ui.Box(c).Size(float32(lanes*laneWidth+4), rowHeight).Draw(func(p *ui.Painter, r ui.Rect) {
				drawRow(p, r, row, unpushed)
			})
			if unpushed {
				g.Tooltip(loc.Unpushed())
			}
		}
		if !prefs.HistoryRefsRight {
			refs()
			hash()
		}
		subject := ui.Text(c, cm.Subject).SingleLine().Grow(1).Basis(0)
		if head {
			subject.Bold()
		}
		if prefs.HistoryRefsRight {
			refs()
			hash()
		}
		ui.Text(c, cm.Author).TextColor(muted).SingleLine().Width(120)
		ui.Text(c, cm.Time.Format("2006-01-02 15:04")).TextColor(muted).Font("monospace").FontSize(11).Width(110)
	})
}

// historyBranches chooses whose commits the history shows, as IntelliJ's
// Branch filter: the current branch's, all of them, or one's (#45), to
// cherry-pick another branch's commits without switching to it.
func (a *app) historyBranches(c *ui.Context) {
	label := a.scope.Ref
	switch label {
	case "HEAD":
		label = loc.HistoryCurrentBranch()
	case "":
		label = loc.HistoryAllBranches()
	}
	choose := func(m *ui.Menu, label, ref string) {
		if m.Item(label).Checked(a.scope.Ref == ref).Chosen() {
			a.setScope(git.Scope{Ref: ref, Path: a.scope.Path})
		}
	}
	ui.Button(c.Key("history-branches"), label+" ▾").Label(loc.HistoryBranchFilter()).Tooltip(loc.HistoryBranchFilter()).Menu(func(m *ui.Menu) {
		choose(m, loc.HistoryCurrentBranch(), "HEAD")
		choose(m, loc.HistoryAllBranches(), "")
		if len(a.branches) > 0 {
			m.Separator()
			for _, b := range a.branches {
				choose(m, b, b)
			}
		}
		if len(a.remotes) > 0 {
			m.Submenu(loc.BranchesRemote(), func(m *ui.Menu) {
				for _, b := range a.remotes {
					choose(m, b, b)
				}
			})
		}
	})
}

// historyColumns is the history's menu of its columns, as IntelliJ's: the
// commit hash, the tags and the branches can be shown or left out, and
// shown after the subject rather than before it.
func (a *app) historyColumns(c *ui.Context) {
	iconMenu(c, "more", loc.HistoryColumns(), func(m *ui.Menu) {
		if m.Item(loc.HistoryShowHash()).Checked(prefs.HistoryHash).Chosen() {
			prefs.HistoryHash = !prefs.HistoryHash
			prefs.save()
		}
		if m.Item(loc.HistoryShowTags()).Checked(!prefs.HideHistoryTags).Chosen() {
			prefs.HideHistoryTags = !prefs.HideHistoryTags
			prefs.save()
		}
		if m.Item(loc.HistoryShowBranches()).Checked(!prefs.HideHistoryBranches).Chosen() {
			prefs.HideHistoryBranches = !prefs.HideHistoryBranches
			prefs.save()
		}
		m.Separator()
		if m.Item(loc.HistoryRefsRight()).Checked(prefs.HistoryRefsRight).Chosen() {
			prefs.HistoryRefsRight = !prefs.HistoryRefsRight
			prefs.save()
		}
	})
}

// drawRow paints a row of the graph: its lines, then the commit's dot.
func drawRow(p *ui.Painter, r ui.Rect, row *graph.Row, unpushed bool) {
	x := func(lane int) float32 { return r.X + 2 + float32(lane)*laneWidth + laneWidth/2 }
	y := func(at graph.Y) float32 { return r.Y + float32(at)*r.H/2 }
	limit := float32(maxLanes) * laneWidth
	for _, l := range row.Lines {
		if l.From.Lane >= maxLanes && l.To.Lane >= maxLanes {
			continue
		}
		x0, y0, x1, y1 := x(l.From.Lane), y(l.From.Y), x(l.To.Lane), y(l.To.Y)
		x0, x1 = min(x0, r.X+limit), min(x1, r.X+limit)
		color := laneColor(l.Color)
		if unpushed && l.From.Lane == row.Lane && l.To.Lane == row.Lane {
			color = unpushedColor
		}
		if x0 == x1 {
			p.Line(x0, y0, x1, y1, 1.6, color)
			continue
		}
		var path ui.Path
		mid := (y0 + y1) / 2
		path.MoveTo(x0, y0).CubeTo(x0, mid, x1, mid, x1, y1)
		p.StrokePath(&path, 1.6, color)
	}
	if row.Lane < maxLanes {
		cx, cy := x(row.Lane), y(graph.Mid)
		color := laneColor(row.Color)
		if unpushed {
			color = unpushedColor
		}
		p.Fill(ui.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}, color, 4)
	}
}

// compareChosen compares the two commits chosen, ⌘-clicking, the older
// to the newer, and reports whether two are.
func (a *app) compareChosen() bool {
	if a.logChosen.Len() != 2 {
		return false
	}
	var rows []int
	for i := range a.commits {
		if a.logChosen.Has(a.commits[i].Hash) {
			rows = append(rows, i)
		}
	}
	if len(rows) != 2 {
		return false
	}
	newer, older := a.commits[rows[0]], a.commits[rows[1]] // the list is newest first
	a.showCompare(loc.CompareTitle(older.Short(), newer.Short()), older.Hash, newer.Hash)
	return true
}

// searchField is the history's search: an input with a magnifier, which
// says what it searches, and a button clearing it.
func (a *app) searchField(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Width(280).Height(28).Gap(6).PaddingX(8).Radius(6).AlignItems(ui.Center).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Icon(c, icons["search"]).Size(13, 13).TextColor(t.TextMuted)
		ui.TextInputBase(c, &a.search).Placeholder(loc.SearchPlaceholder(shortcut("F"))).Label(loc.SearchHistory()).
			Grow(1).Bind(&a.searchBox)
		if a.search != "" && iconButton(c, "x", loc.ClearSearch()) {
			a.search = ""
		}
	})
}
