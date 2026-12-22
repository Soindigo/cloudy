package app

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
)

// 快捷键's picture is a keyboard, the keys Cloudy has lit on it with what
// each does: those of one combination of modifiers at a time. The action
// chosen, on the keyboard or in the list of all of them, is set in the bar
// under it.

// A boardKey is a key of the keyboard drawn: its name in a combination, ""
// for one that is only held or cannot be recorded; what is on it, where
// that is not its name; and its width, of the 60 of a row.
type boardKey struct {
	name, shown string
	span        int
}

// keyBoard is the keyboard, a row of function keys over it where one of
// them is used (boardFKeys).
var keyBoard = func() [][]boardKey {
	plain := func(names string) []boardKey {
		var out []boardKey
		for _, n := range strings.Fields(names) {
			out = append(out, boardKey{n, n, 4})
		}
		return out
	}
	row := func(parts ...[]boardKey) []boardKey { return slices.Concat(parts...) }
	one := func(name, shown string, span int) []boardKey { return []boardKey{{name, shown, span}} }
	alt, super := "Alt", "Win"
	switch runtime.GOOS {
	case "darwin":
		alt, super = "Option", "Cmd"
	case "linux":
		super = "Super"
	}
	return [][]boardKey{
		row(plain("` 1 2 3 4 5 6 7 8 9 0 - ="), one("Backspace", "Back", 8)),
		row(one("Tab", "Tab", 6), plain("Q W E R T Y U I O P [ ]"), one("\\", "\\", 6)),
		row(one("", "Caps", 7), plain("A S D F G H J K L ; '"), one("Enter", "Enter", 9)),
		row(one("Shift", "Shift", 8), plain("Z X C V B N M , . /"), one("", "Fn", 4), one("Up", "↑", 4), one("Delete", "Del", 4)),
		row(one("Ctrl", "Ctrl", 5), one("Super", super, 5), one("Alt", alt, 5), one("Space", "Space", 25), one("Alt", alt, 4), one("", "Menu", 4),
			one("Left", "←", 4), one("Down", "↓", 4), one("Right", "→", 4)),
	}
}()

var boardFKeys = func() []boardKey {
	var out []boardKey
	for i := range 12 {
		n := fmt.Sprint("F", i+1)
		out = append(out, boardKey{n, n, 5})
	}
	return out
}()

// shortcutCaps are what the actions are called on a key.
var shortcutCaps = map[string]string{
	"play": "播放", "next": "下一首", "prev": "上一首", "again": "再听", "volume-up": "音量+", "volume-down": "音量-",
	"mute": "静音", "like": "喜欢", "show": "窗口", "desk": "歌词", "desk-lock": "锁歌词",
}

// splitKeys is a combination's modifiers, as Ctrl+Alt, and its key.
func splitKeys(keys string) (mods, key string) {
	if i := strings.LastIndex(keys, "+"); i > 0 {
		return keys[:i], keys[i+1:]
	}
	return "", keys
}

// shortcutsHere are the actions there are to set: 喜欢 needs an account.
func (a *app) shortcutsHere() []shortcutAction {
	var out []shortcutAction
	for _, act := range shortcutActions {
		if act.id != "like" || installedSource(accountSource()) {
			out = append(out, act)
		}
	}
	return out
}

// shortcutLayers are the modifiers the keyboard is shown with: the two the
// defaults have, then any other an action was given, none of them (a
// function key alone) last.
func (a *app) shortcutLayers() []string {
	layers := []string{"Ctrl+Alt", "Ctrl+Alt+Shift"}
	alone := false
	for _, act := range a.shortcutsHere() {
		key, _ := a.shortcutShown(act)
		if key == "" {
			continue
		}
		mods, _ := splitKeys(key)
		if mods == "" {
			alone = true
		} else if !slices.Contains(layers, mods) {
			layers = append(layers, mods)
		}
	}
	if alone {
		layers = append(layers, "")
	}
	return layers
}

// layerName is a layer as its switch says it.
func layerName(mods string) string {
	if mods == "" {
		return "单键"
	}
	return strings.ReplaceAll(mods, "+", " + ")
}

// settingsShortcutsPage is 快捷键: the keyboard, then all the actions.
func (a *app) settingsShortcutsPage(k *settingsKit) {
	panicStub()
}

// chooseShortcut has the bar and the keyboard show action id.
func (a *app) chooseShortcut(id string) {
	st := &a.keys.setup
	if st.recording != id {
		st.recording = ""
	}
	st.chosen, st.layer = id, nil
	a.redraw()
}

// shortcutLayer is the layer the keyboard shows: the one picked, else the
// one the action chosen is on.
func (a *app) shortcutLayer(chosen shortcutAction, layers []string) int {
	at := "Ctrl+Alt"
	if picked := a.keys.setup.layer; picked != nil {
		at = *picked
	} else if key, _ := a.shortcutShown(chosen); key != "" {
		at, _ = splitKeys(key)
	}
	return max(0, slices.Index(layers, at))
}

// keyboardHead is the line over the keyboard: whether the keys work in
// other apps too, and how many of them one holds.
func (a *app) keyboardHead(k *settingsKit) {
	panicStub()
}

// keyboard is the keys, those of the layer shown lit.
func (a *app) keyboard(k *settingsKit, acts []shortcutAction, chosen shortcutAction) {
	panicStub()
}

// shortcutBar sets the action chosen: its keys, a press on them recording
// others, why they don't work where they don't, and its switch.
func (a *app) shortcutBar(k *settingsKit, act shortcutAction) {
	panicStub()
}

// shortcutItem is an action in the list of all: its name and its keys.
func (a *app) shortcutItem(k *settingsKit, act shortcutAction, chosen bool) {
	panicStub()
}
