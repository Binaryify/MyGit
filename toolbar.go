package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	loc "mygit/locales"
)

// toolbarButton is a button of the toolbar's the settings show or hide
// and order (#64), kept by its key.
type toolbarButton struct {
	key   string
	label func() string
}

// toolbarButtons are those buttons, in their default order. The ⋯ menu
// and the comments' button aren't: the menu is the way to all the rest,
// the comments' button shows only while there are comments.
var toolbarButtons = []toolbarButton{
	{"fetch", loc.Fetch},
	{"pull", loc.Pull},
	{"pullMerge", loc.PullMerge},
	{"push", loc.PushMenu},
	{"refresh", loc.Refresh},
}

// toolbar is the keys of the buttons shown, in their order: as set, the
// keys unknown left out, or all of them while not set.
func (s *settings) toolbar() []string {
	if s.Toolbar == nil {
		keys := make([]string, len(toolbarButtons))
		for i, b := range toolbarButtons {
			keys[i] = b.key
		}
		return keys
	}
	return slices.DeleteFunc(slices.Clone(s.Toolbar), func(key string) bool {
		return !slices.ContainsFunc(toolbarButtons, func(b toolbarButton) bool { return b.key == key })
	})
}

// setToolbar keeps keys as the buttons shown, saving them; never nil, so
// that none shown stays none.
func (s *settings) setToolbar(keys []string) {
	s.Toolbar = append([]string{}, keys...)
	s.save()
}

// toolbarSettings lists the buttons, those shown first in their order and
// the hidden after them: a check shows one, the arrows move it.
func toolbarSettings(c *ui.Context) {
	t := c.Theme()
	ui.Text(c, loc.ToolbarSection()).Bold().TextColor(t.TextMuted)
	shown := prefs.toolbar()
	rows := slices.Clone(shown)
	for _, b := range toolbarButtons {
		if !slices.Contains(rows, b.key) {
			rows = append(rows, b.key)
		}
	}
	ui.Column(c).Gap(4).Children(func() {
		for _, key := range rows {
			b := toolbarButtons[slices.IndexFunc(toolbarButtons, func(b toolbarButton) bool { return b.key == key })]
			i := slices.Index(shown, key)
			on := i >= 0
			ui.Row(c.Key("toolbar-" + key)).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Checkbox(c, &on, b.label()).Grow(1).OnClick(func() {
					if on {
						prefs.setToolbar(append(shown, key))
					} else {
						prefs.setToolbar(slices.Delete(shown, i, i+1))
					}
				})
				if ui.Button(c, "↑").Label(loc.MoveUp(b.label())).Disabled(i <= 0).Clicked() {
					shown[i-1], shown[i] = shown[i], shown[i-1]
					prefs.setToolbar(shown)
				}
				if ui.Button(c, "↓").Label(loc.MoveDown(b.label())).Disabled(!on || i == len(shown)-1).Clicked() {
					shown[i], shown[i+1] = shown[i+1], shown[i]
					prefs.setToolbar(shown)
				}
			})
		}
	})
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, loc.ToolbarHint()).FontSize(11).TextColor(t.TextMuted).Wrap().Grow(1).Basis(0)
		if ui.Button(c, loc.ToolbarDefault()).Disabled(prefs.Toolbar == nil).Clicked() {
			prefs.Toolbar = nil
			prefs.save()
		}
	})
}
