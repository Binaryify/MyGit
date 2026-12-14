package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mygit/internal/git"
	"mygit/internal/sysproxy"
	loc "mygit/locales"
)

// settings are the choices kept between launches, shared by the windows,
// in a JSON file.
type settings struct {
	Editor         string           `json:"editor"`             // the command opening files, "" for the system's app
	Terminal       string           `json:"terminal,omitempty"` // the terminal opening a repository's folder, an app's name on macOS, "" for the system's (#56)
	Language       string           `json:"language"`           // the language chosen, "" for the system's
	Theme          mygo.ThemeSource `json:"theme,omitempty"`    // light or dark, "" for the system's
	Unified        bool             `json:"unified"`
	Whitespace     string           `json:"whitespace,omitempty"`     // what the diffs leave out of whitespace changes, a whitespaceModes' key
	FoldUnchanged  bool             `json:"foldUnchanged"`            // a changed file's lines away from its changes, as it shows whole
	Wrap           bool             `json:"wrap"`                     // the diffs wrap long lines rather than scrolling them sideways
	FoldedBranches map[string]bool  `json:"foldedBranches,omitempty"` // the branches' popover's sections folded, by kind
	TreeView       bool             `json:"treeView"`                 // the lists of files show as trees
	OneList        bool             `json:"oneList,omitempty"`        // the changes in one list, a check saying what the commit includes, as IDEA's (#37)
	CommitAll      bool             `json:"commitAll,omitempty"`      // a commit's files show one after another (#44)
	Annotate       bool             `json:"annotate,omitempty"`       // the diffs show who last changed their lines beside them (#51)
	ChangeWords    bool             `json:"changeWords,omitempty"`    // the files' marks in the app's language, not git's letters (#53)
	// The history's columns, as its menu sets them: the commit hash,
	// tags and branches, and whether they show before the subject or
	// after it.
	HistoryHash         bool            `json:"historyHash,omitempty"`
	HideHistoryTags     bool            `json:"hideHistoryTags,omitempty"`
	HideHistoryBranches bool            `json:"hideHistoryBranches,omitempty"`
	HistoryRefsRight    bool            `json:"historyRefsRight,omitempty"`
	OverviewW           float32         `json:"overviewW,omitempty"`   // the overview strip's width, 0 for the default
	HiddenRepos         map[string]bool `json:"hiddenRepos,omitempty"` // the workspace's repositories hidden, by location
	SidebarW            float32         `json:"sidebarW"`
	SidebarHidden       bool            `json:"sidebarHidden,omitempty"` // the sidebar folded away, for the room its changes need
	LogH                float32         `json:"logH"`
	FilesW              float32         `json:"filesW"`
	StagedPct           float32         `json:"stagedPct"`         // of the changes' room, the staged changes', in percent
	Proxy               string          `json:"proxy,omitempty"`   // the downloads', "" for the system's
	Remotes             []string        `json:"remotes,omitempty"` // repositories on other computers opened lately, host:dir
	Recent              []string        `json:"recent,omitempty"`  // the folders opened lately here and there, the latest first
	AI                  aiSettings      `json:"ai,omitempty"`      // the model writing commit messages
	Toolbar             []string        `json:"toolbar"`           // the toolbar's buttons shown, in order, nil for all as they come (#64)
	path                string
}

// whitespaceMode is a choice of what the diffs leave out of whitespace
// changes, kept by its key.
type whitespaceMode struct {
	key   string
	ws    git.Whitespace
	label func() string
}

// whitespaceModes are IntelliJ's choices, with blank lines alone besides.
var whitespaceModes = []whitespaceMode{
	{"", git.Whitespace{}, loc.WhitespaceKept},
	{"trim", git.Whitespace{Trim: true}, loc.TrimWhitespace},
	{"space", git.Whitespace{Space: true}, loc.IgnoreSpace},
	{"blank", git.Whitespace{BlankLines: true}, loc.IgnoreBlankLines},
	{"all", git.Whitespace{Space: true, BlankLines: true}, loc.IgnoreSpaceAndBlankLines},
}

// whitespaceMode is the mode chosen, not leaving out any for a key unknown.
func (s *settings) whitespaceMode() whitespaceMode {
	i := slices.IndexFunc(whitespaceModes, func(m whitespaceMode) bool { return m.key == s.Whitespace })
	return whitespaceModes[max(i, 0)]
}

// whitespace is what the diffs leave out of whitespace changes.
func (s *settings) whitespace() git.Whitespace { return s.whitespaceMode().ws }

// setWhitespace chooses the mode leaving out ws, saving it.
func (s *settings) setWhitespace(ws git.Whitespace) {
	for _, m := range whitespaceModes {
		if m.ws == ws {
			s.Whitespace = m.key
		}
	}
	s.save()
}

var prefs = &settings{SidebarW: 300, LogH: 360, FilesW: 260, StagedPct: 30}

func loadSettings() {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	prefs.path = filepath.Join(dir, "MyGit", "settings.json")
	if data, err := os.ReadFile(prefs.path); err == nil {
		prefs.read(data)
	}
	_ = sysproxy.Set(prefs.Proxy)
	applyTheme(prefs.Theme) // the app starts in it
}

// read takes the settings from their file's data, the whitespace left out
// as 0.3.16 and those before kept it too.
func (s *settings) read(data []byte) {
	_ = json.Unmarshal(data, s)
	var old struct {
		Space bool `json:"ignoreWhitespace"`
		Blank bool `json:"ignoreBlankLines"`
	}
	if json.Unmarshal(data, &old) == nil && s.Whitespace == "" {
		s.setWhitespace(git.Whitespace{Space: old.Space, BlankLines: old.Blank})
	}
}

// applyTheme makes the app light, dark or the system's; tests replace it,
// as it waits for the app's main thread.
var applyTheme = mygo.Theme.SetSource

func (s *settings) save() {
	if s.path == "" {
		return // tests
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	_ = os.WriteFile(s.path, data, 0o644)
}

// diffLayout is how diffs lay their sides out, as set.
func diffLayout() editor.DiffLayout {
	if prefs.Unified {
		return editor.DiffUnified
	}
	return editor.DiffSplit
}

// overviewWidth is the overview strip's width, in DIPs: wider than it
// was by default, and as the pointer dragged its edge.
func overviewWidth() float32 {
	if prefs.OverviewW <= 0 {
		return 18
	}
	return min(max(prefs.OverviewW, 8), 64)
}

// editorChoices are the editors to choose, the first the system's default
// and the last any other, in the language shown.
func editorChoices() []string {
	return []string{loc.EditorSystem(), "code", "cursor", "zed", "subl", "idea", loc.EditorOther()}
}

// terminalPlaceholder and terminalHint say what the terminal's setting
// takes on this system: an app's name on macOS, a command elsewhere.
func terminalPlaceholder() string {
	switch runtime.GOOS {
	case "darwin":
		return "Terminal"
	case "windows":
		return "wt"
	}
	return "x-terminal-emulator"
}

func terminalHint() string {
	if runtime.GOOS == "darwin" {
		return loc.TerminalHintApp()
	}
	return loc.TerminalHintCommand()
}

// scrollbarRoom is what a dialog's scrolling form leaves clear on its
// right: the scroll bar's track, 12 DIPs, and a little more.
const scrollbarRoom = 14

// settingsDialog is the settings, open or not, in a repository's window
// or the welcome window.
type settingsDialog struct {
	open     bool
	proxyErr string   // why the proxy written isn't one
	ai       aiDialog // the AI's settings, a dialog of their own over these
}

func (a *app) settingsView(c *ui.Context) {
	a.settings.view(c, true, func() {
		a.reloadDiff()
		a.refresh() // the one list's setting changes how the changes split (#37)
	})
}

// view shows the settings while they are open, the shortcuts too in a
// repository's window, and saves them as they close, then calls closed.
func (d *settingsDialog) view(c *ui.Context, withShortcuts bool, closed func()) {
	if !d.open {
		return
	}
	defer d.ai.view(c) // over the settings, built after them
	t := c.Theme()
	if ui.Modal(c, &d.open, func() {
		// The title and Done stay in view, the settings between scrolling
		// in a window too short for them all.
		_, h := c.Size()
		ui.Column(c).Gap(12).Width(dialogWidth(c, 440)).Children(func() {
			ui.Text(c, loc.Settings()).Bold().FontSize(15)
			// Room on the right for the scroll bar, which floats over
			// what it scrolls and would cover the fields' edges.
			ui.Scroll(c).MaxHeight(h-t.Space(40)).Gap(12).Padding(0, scrollbarRoom, 0, 0).Children(func() {
				ui.Text(c, loc.ExternalEditor()).Bold().TextColor(t.TextMuted)
				choices := editorChoices()
				choice := prefs.Editor
				switch choice {
				case "":
					choice = choices[0]
				case "code", "cursor", "zed", "subl", "idea":
				default:
					choice = choices[len(choices)-1]
				}
				if ui.Select(c, &choice, choices).Label(loc.ExternalEditor()).Changed() {
					switch choice {
					case choices[0]:
						prefs.Editor = ""
					case choices[len(choices)-1]:
						prefs.Editor = " " // typed below
					default:
						prefs.Editor = choice
					}
				}
				if choice == choices[len(choices)-1] {
					ui.TextInput(c, &prefs.Editor).Placeholder(loc.EditorCommandPlaceholder()).Label(loc.EditorCommand())
				}
				ui.Text(c, loc.EditorLineHint()).FontSize(11).TextColor(t.TextMuted)
				ui.Text(c, loc.TerminalSetting()).Bold().TextColor(t.TextMuted)
				ui.TextInput(c, &prefs.Terminal).Placeholder(terminalPlaceholder()).Label(loc.TerminalSetting())
				ui.Text(c, terminalHint()).FontSize(11).TextColor(t.TextMuted).Wrap()
				ui.Text(c, loc.Language()).Bold().TextColor(t.TextMuted)
				languageSelect(c)
				ui.Text(c, loc.Appearance()).Bold().TextColor(t.TextMuted)
				themeSelect(c)
				// The sidebar's way back for those who never learn the key.
				shown := !prefs.SidebarHidden
				// A checkbox, not a toggle button: a toggle reads as a button
				// to press and gives no room for the hint (#41).
				ui.Checkbox(c, &shown, loc.ShowSidebarSetting()).OnClick(func() {
					prefs.SidebarHidden = !shown
					prefs.save()
				})
				if ui.Checkbox(c, &prefs.OneList, loc.OneList()).Changed() {
					prefs.save()
				}
				ui.Text(c, loc.OneListHint()).FontSize(11).TextColor(t.TextMuted).Wrap()
				if ui.Checkbox(c, &prefs.ChangeWords, loc.ChangeWords()).Changed() {
					prefs.save()
				}
				ui.Text(c, loc.ChangeWordsHint()).FontSize(11).TextColor(t.TextMuted).Wrap()
				toolbarSettings(c)
				ui.Text(c, loc.DiffSection()).Bold().TextColor(t.TextMuted)
				ui.Checkbox(c, &prefs.Unified, loc.DiffUnified())
				whitespaceSelect(c)
				ui.Text(c, loc.NetworkSection()).Bold().TextColor(t.TextMuted)
				if ui.TextInput(c, &prefs.Proxy).Placeholder(loc.ProxyPlaceholder()).Label(loc.Proxy()).Changed() {
					d.proxyErr = ""
					if err := sysproxy.Set(prefs.Proxy); err != nil {
						d.proxyErr = loc.ProxyInvalid()
					}
				}
				if d.proxyErr != "" {
					ui.Text(c, d.proxyErr).FontSize(11).TextColor(t.Danger)
				} else {
					ui.Text(c, loc.ProxyHint()).FontSize(11).TextColor(t.TextMuted).Wrap()
				}
				d.aiEntry(c)
				if withShortcuts {
					ui.Text(c, loc.Shortcuts()).Bold().TextColor(t.TextMuted)
					ui.Column(c).Gap(6).Children(func() {
						for _, k := range shortcuts() {
							ui.Row(c.Key(k.keys)).Gap(12).Children(func() {
								ui.Text(c, k.keys).Font("monospace").FontSize(12).Width(96)
								ui.Text(c, k.does).FontSize(12).TextColor(t.TextMuted).Grow(1).Basis(0)
							})
						}
					})
				}
			})
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.PrimaryButton(c, loc.Done()).Clicked() {
					d.open = false
				}
			})
		})
	}).Dismissed() || !d.open {
		prefs.save()
		if closed != nil {
			closed()
		}
	}
}

// keyBinding is a shortcut the window answers to, and what it does.
type keyBinding struct{ keys, does string }

// shortcuts are the keys the window answers to, as the settings list them,
// in the language shown.
func shortcuts() []keyBinding {
	return []keyBinding{
		{shortcut("K"), loc.ShortcutCommands()},
		{shortcut("P"), strings.TrimSuffix(loc.GoToFile(), "…")},
		{shortcut("F"), loc.SearchHistory()},
		{shortcut("B"), loc.ToggleSidebar()},
		{shortcut("↩"), loc.Commit()},
		{shiftShortcut("↩"), loc.CommitAndPush()},
		{shortcut("S"), loc.ShortcutSave()},
		{"F7", loc.NextChange()},
		{shiftKey("F7"), loc.PreviousChange()},
		{shortcut("R"), loc.Refresh()},
		{shortcut("O"), strings.TrimSuffix(loc.MenuOpenRepo(), "…")},
		{shiftShortcut("O"), strings.TrimSuffix(loc.SshMenu(), "…")},
		{shortcut(","), strings.TrimSuffix(loc.SettingsMenu(), "…")},
		{loc.ShortcutSpace(), loc.ShortcutStage()},
		{loc.ShortcutDelete(), loc.ShortcutDiscard()},
		{shortcut(loc.ShortcutClick()), loc.ShortcutCompare()},
	}
}

// themeSelect picks the app's appearance: the system's, light or dark,
// for every window at once.
func themeSelect(c *ui.Context) {
	sources := []mygo.ThemeSource{mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark}
	labels := []string{loc.ThemeSystem(), loc.ThemeLight(), loc.ThemeDark()}
	choice := labels[max(slices.Index(sources, prefs.Theme), 0)]
	if ui.Select(c.Key("theme"), &choice, labels).Label(loc.Appearance()).Changed() {
		prefs.Theme = sources[slices.Index(labels, choice)]
		if prefs.Theme == mygo.ThemeSystem {
			prefs.Theme = ""
		}
		prefs.save()
		applyTheme(prefs.Theme)
	}
}

// whitespaceSelect picks what the diffs leave out of whitespace changes.
func whitespaceSelect(c *ui.Context) {
	labels := make([]string, len(whitespaceModes))
	for i, m := range whitespaceModes {
		labels[i] = m.label()
	}
	choice := prefs.whitespaceMode().label()
	if ui.Select(c.Key("whitespace"), &choice, labels).Label(loc.WhitespaceChanges()).Changed() {
		prefs.Whitespace = whitespaceModes[slices.Index(labels, choice)].key
		prefs.save()
	}
}

// languageSelect picks the language the app shows: the system's, or one
// of those it is written in, each named in itself.
func languageSelect(c *ui.Context) {
	tags := mygo.App.Languages()
	labels := []string{loc.LanguageSystem()}
	for _, tag := range tags {
		labels = append(labels, i18n.Autonym(tag))
	}
	choice := labels[0]
	if i := slices.Index(tags, prefs.Language); i >= 0 {
		choice = labels[i+1]
	}
	if ui.Select(c.Key("language"), &choice, labels).Label(loc.Language()).Changed() {
		tag := ""
		if i := slices.Index(labels, choice); i > 0 {
			tag = tags[i-1]
		}
		prefs.Language = tag
		prefs.save()
		mygo.App.SetLocale(tag)
	}
}
