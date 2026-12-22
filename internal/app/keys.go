package app

import (
	"log"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

type shortcutAction struct {
	id, label string
	keys      []string
	do        func(a *app)
}

// shortcutActions are the keys that work from any app. The first key of
// each that no other app holds is used, for no one key is free on every
// computer. A custom key in the settings replaces the defaults.
var shortcutActions = []shortcutAction{
	{"play", "播放/暂停", []string{"Ctrl+Alt+P", "Ctrl+Alt+Space", "Ctrl+Alt+Home"}, func(a *app) { a.pl.TogglePlay() }},
	{"next", "下一首", []string{"Ctrl+Alt+Right"}, func(a *app) { a.pl.Next() }},
	{"prev", "上一首", []string{"Ctrl+Alt+Left"}, func(a *app) { a.pl.Prev() }},
	// No key of its own: one more would take another from the listener's
	// other apps. They choose one (a viewer, 2026-12-11).
	{"again", "再听一遍", nil, func(a *app) { a.toggleAgain() }},
	{"volume-up", "音量 +", []string{"Ctrl+Alt+Up"}, func(a *app) { a.nudgeVolume(0.05) }},
	{"volume-down", "音量 -", []string{"Ctrl+Alt+Down"}, func(a *app) { a.nudgeVolume(-0.05) }},
	{"mute", "静音/取消静音", []string{"Ctrl+Alt+Shift+M"}, func(a *app) { a.toggleMute() }},
	{"like", "喜欢当前歌曲", []string{"Ctrl+Alt+V", "Ctrl+Alt+L"}, func(a *app) { a.likeCurrent() }},
	{"show", "显示/隐藏窗口", []string{"Ctrl+Alt+M"}, func(a *app) { a.toggleWindow() }},
	{"desk", "桌面歌词 开/关", []string{"Ctrl+Alt+D", "Ctrl+Alt+Shift+D"}, func(a *app) { a.toggleDeskLyrics() }},
	{"desk-lock", "桌面歌词 锁定/解锁", []string{"Ctrl+Alt+Shift+K"}, func(a *app) { a.toggleDeskLock() }},
}

// These are the system's shortcut registry; tests replace them.
var (
	registerShortcut   = mygo.GlobalShortcut.Register
	unregisterShortcut = mygo.GlobalShortcut.Unregister
)

// applyGlobalKeys registers the keys that work from any app, or lets them go.
// Other apps may hold all of those of something: keys.taken has it, and
// keys.holder says who, where it can tell.
func (a *app) applyGlobalKeys() {
	for _, key := range a.keys.held {
		unregisterShortcut(key)
	}
	a.keys.held, a.keys.taken, a.keys.holder = nil, map[string]bool{}, ""
	a.keys.bound = map[string]string{}
	if isolatedProfile || !a.settings.GlobalKeys {
		return
	}
	for _, k := range shortcutActions {
		keys := k.keys
		custom, off := a.shortcutSetting(k.id)
		if off {
			continue // turned off by the listener: no key, none taken
		}
		if custom != "" {
			keys = []string{custom}
		}
		if len(keys) == 0 {
			continue // none chosen, none held
		}
		do, taken := k.do, true
		for _, key := range keys {
			err := registerShortcut(key, func() {
				do(a)
				a.syncThumbs()
				a.redraw()
			})
			if err == nil {
				taken = false
				a.keys.held = append(a.keys.held, key)
				a.keys.bound[k.id] = key
				break
			}
			log.Printf("shortcut %s: %v", key, err)
		}
		if taken {
			a.keys.taken[k.id] = true
		}
	}
	if len(a.keys.taken) > 0 {
		a.keys.holder = keyHolder()
	}
}

// shortcutSetting is the key the listener chose for action id, "" for its
// default, and whether they turned it off: off, it keeps the key it had,
// for on again to have it back.
func (a *app) shortcutSetting(id string) (key string, off bool) {
	v := strings.TrimSpace(a.settings.Shortcuts[id])
	if v == shortcutOff {
		return "", true
	}
	if rest, ok := strings.CutPrefix(v, shortcutOff+":"); ok {
		return rest, true
	}
	return v, false
}

// toggleAgain has the song playing play once more as it ends, or not any
// more, as the song menu's 再听一遍 does. Not in a room, where both hear the
// same.
func (a *app) toggleAgain() {
	if a.pl.Current() == nil || a.together.in {
		return
	}
	on := !a.pl.Again()
	a.pl.SetAgain(on)
	a.toast = "这首播完再听一遍"
	if !on {
		a.toast = "播完不再重听"
	}
	a.redraw()
}

// pauseKeys lets go of the global shortcuts and turns off the menu items
// with keys while a shortcut is recorded, and takes them back after: the
// system runs a registered hot key, and the window a menu item's key,
// before the recording sees the keys, so that Ctrl+← skipped back a song
// instead of being recorded.
func (a *app) pauseKeys(on bool) {
	if a.keys.paused == on {
		return
	}
	a.keys.paused = on
	for _, it := range a.keys.items {
		it.SetEnabled(!on)
	}
	if !on {
		a.applyGlobalKeys()
		return
	}
	for _, key := range a.keys.held {
		unregisterShortcut(key)
	}
	a.keys.held = nil
}

// toggleWindow shows the window when it is hidden, and hides it when it is
// showing, for the global shortcut.
func (a *app) toggleWindow() {
	if a.win == nil {
		return
	}
	if a.win.IsVisible() {
		a.hideMain()
		return
	}
	a.showMain()
}

func (a *app) nudgeVolume(by float64) {
	a.volume = math.Max(0, math.Min(a.volume+by, 1))
	a.pl.SetVolume(a.volume)
	a.keepVolume()
}

// sleepChoices are how long music can play on for.
var sleepChoices = []struct {
	label   string
	minutes int
}{
	{"不定时", 0},
	{"15 分钟后", 15},
	{"30 分钟后", 30},
	{"45 分钟后", 45},
	{"60 分钟后", 60},
	{"90 分钟后", 90},
	{"播完当前歌曲", sleepAfterSong},
}

// sleepAfterSong is the choice that pauses as the song playing ends.
const sleepAfterSong = -1

// setSleep pauses the music after so many minutes, none to not, or as the
// song playing ends for sleepAfterSong.
func (a *app) setSleep(minutes int) {
	if a.sleep.timer != nil {
		a.sleep.timer.Stop()
		a.sleep.timer = nil
	}
	a.sleep.minutes, a.sleep.at = minutes, time.Time{}
	a.pl.StopAfterSong = minutes == sleepAfterSong
	if minutes <= 0 {
		return
	}
	d := time.Duration(minutes) * time.Minute
	a.sleep.at = time.Now().Add(d)
	a.sleep.timer = time.AfterFunc(d, func() { a.post(a.sleepNow) })
}

// sleepNow is the time up: the music fades out as it pauses.
func (a *app) sleepNow() {
	a.setSleep(0)
	if a.pl.Playing() {
		a.pl.TogglePlay()
		a.toast = "定时结束，已暂停播放"
	}
}

// sleepRow lets the listener choose when the music stops, and says when.
func (a *app) sleepRow(row func(string, string, func())) {
	panicStub()
}

// lyricShift is how far the lyrics of a song are moved on from what plays,
// as the listener set them.
func (a *app) lyricShift(ref music.Ref) time.Duration {
	return time.Duration(a.settings.LyricShift[ref]) * time.Millisecond
}

// lyricPos is where in the lyrics of the song playing the music is.
func (a *app) lyricPos() time.Duration {
	pos := a.pl.Position()
	if tr := a.pl.Current(); tr != nil {
		pos += a.lyricShift(tr.Ref())
	}
	return pos
}

// lyricScale is how much larger than as designed the lyrics are.
func (a *app) lyricScale() float32 {
	if s := a.settings.LyricScale; s > 0 {
		return float32(s)
	}
	return 1
}

// lyricTools are under the volume while the pointer is over the window, in
// at, a box in the row of the cover and the lyrics: their size, and how early
// or late they run, kept for each song. They are of the view rather than over
// it, as the tabs are: two capsules in a hairline, their words as faint as
// the tabs' until the pointer is on them, and a value set brighter than one
// left as it was. set says which of them the lyrics showing have use for.
func (a *app) lyricTools(id music.Ref, at ui.Rect, set lyricToolSet) {
	panicStub()
}

// lyricWheelRest is how long the wheel rests before what it set is kept.
const lyricWheelRest = 600 * time.Millisecond

// lyricWheelOn makes the wheel over b adjust a value in fine steps: one a
// notch, up for more, a touchpad's finer deltas adding up to one.
func (a *app) lyricWheelOn(b ui.Element, hint string, step func(int)) {
	panicStub()
}

// lyricToolSet is which of the lyrics' tools the lyrics showing have use
// for, each set holding those before it.
type lyricToolSet int

const (
	// lyricToolsNone: none, while the lyrics load or for a song without words.
	lyricToolsNone lyricToolSet = iota
	// lyricToolsPlain: their size, for lyrics without times.
	lyricToolsPlain
	// lyricToolsAll: their times and what shows under each line too.
	lyricToolsAll
)

// seekStep is how far ← and → move.
const seekStep = 5 * time.Second

// seekKeys has ← and → go back and on seekStep, held down again and again,
// anywhere in the window (#118; the owner, 2026-12-01): on the window, not
// its root, which takes keys only while the focus is in it, so that they
// worked on Now Playing until a click on nothing took the focus away.
// Where the arrows mean something else they are left to it: typing (the
// caller leaves them out then), a menu, a dialog, the settings, the volume
// open, and a row of choices, as a segmented control, which takes them
// before the window does.
func (a *app) seekKeys() {
	panicStub()
}

// seekBy moves playback by d, within the song: back before its start is
// its start, and on past its end stops short of it, which would end the
// song as the keys are held.
func (a *app) seekBy(d time.Duration) {
	if a.pl.Current() == nil {
		return
	}
	dur := a.pl.Duration()
	to := max(a.pl.Position()+d, 0)
	if dur > 0 {
		to = min(to, max(dur-time.Second, 0))
	}
	a.pl.Seek(to)
}
