package app

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

type settingsCategory int

const (
	settingsAccount settingsCategory = iota
	settingsPlayback
	settingsNowPlaying
	settingsLyrics
	settingsAppearance
	settingsHome
	settingsStorage
	settingsShortcuts
	settingsSystem
	settingsPlugins
	settingsAbout
	settingsCategoryCount
)

// settingsCategories are the settings' destinations, in the order the
// sidebar lists them, the account first, as a card of its own: gap sets
// one apart from those above it.
var settingsCategories = [...]struct {
	label string
	gap   bool
	icon  *ui.SVG
}{
	{"账号", false, iconUser},
	{"播放", false, iconHeadset},
	{"播放页", false, iconSparkles},
	{"歌词", false, iconLyrics},
	{"外观", true, iconSun},
	{"首页与侧栏", false, iconHome},
	{"下载与缓存", true, iconDownload},
	{"快捷键", false, iconKeyboard},
	{"系统", false, iconMonitor},
	{"插件", false, iconPuzzle},
	{"关于", true, iconInfo},
}

var (
	iconSparkles = strokeIcon(`<path d="M12 3l1.8 4.7L18.5 9.5l-4.7 1.8L12 16l-1.8-4.7L5.5 9.5l4.7-1.8z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8z"/>`)
	iconKeyboard = strokeIcon(`<rect x="2.5" y="6" width="19" height="12" rx="2.5"/><path d="M6.5 10h.01M10 10h.01M14 10h.01M17.5 10h.01M8 14h8"/>`)
	iconExternal = strokeIcon(`<path d="M14 4h6v6"/><path d="M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>`)
	iconWarn     = strokeIcon(`<path d="M12 4 2.5 20h19z"/><path d="M12 10v4.5M12 17.5h.01"/>`)
)

// warnColor is the color of a word of caution under a setting.
var warnColor = style.Hex("#e0a84e")

// dangerColor is the color of a button that deletes what it names.
var dangerColor = style.Hex("#e5484d")

// openSettings shows the settings over the main window, where its glass has
// the app to show through: a window of its own would have nothing under it.
func (a *app) openSettings() {
	a.closePrivateMessages()
	a.measureCache()
	a.measureOtherCache()
	a.dl.pathDraft = a.downloadFolder()
	a.settingsView.query = ""
	a.settingsView.open = true
	a.settingsView.fromNp = false
	a.showMain()
	a.redraw()
}

// openSettingsAt shows the settings at a category.
func (a *app) openSettingsAt(category settingsCategory) {
	a.settingsView.tab = category
	a.openSettings()
}

// changed applies the settings everywhere and keeps them.
func (a *app) changed() {
	panicStub()
}

// settingsPanel is the settings, a pane over the window while they are open.
func (a *app) settingsPanel() {
	panicStub()
}

// settingsScrolled reports whether the page shown is scrolled off its top.
func (a *app) settingsScrolled() bool {
	panicStub()
	var r0 bool
	return r0
}

// settingsPlate is a small control's fill over what scrolls under it.
func (a *app) settingsPlate() style.Color {
	if a.pal.dark {
		return style.Hex("#3a3940")
	}
	return white
}

func (a *app) globalGlassDialog() {
	panicStub()
}

// settingsSidebar keeps the destinations, and the search over all of them,
// visible while their contents scroll.
func (a *app) settingsSidebar() {
	panicStub()
}

// settingsNavItems are the categories: who listens first, as a card,
// then the rest, each with its icon on a small square, the accent's
// where it is the one chosen.
func (a *app) settingsNavItems(ink paneInk, searching bool) {
	panicStub()
}

// A settingsKit builds the rows of the settings: in groups, on cards, with
// hairlines between. While the listener searches, it builds only the rows
// whose words match, and the groups and categories that have one; to know
// which, a category is first run as a probe, which counts rows and builds
// nothing.
type settingsKit struct {
	a     *app
	c     *ui.Context
	ink   paneInk
	query string // what is searched, lowered; empty while not searching
	// searching is whether the listener searches, while a group whose
	// title matched shows all its rows, query emptied.
	searching bool
	probe     bool // counting the rows that match, building nothing
	// plain is the settings' own way with rows: a row is its name and
	// its control, on one line; what more there is to say of it is said
	// under its card (foot), or as the pointer rests on it, unless it
	// is a caution, or says how things stand (settingRow.keep).
	plain bool
	hits  int // rows that matched in a probe
	rows  int // rows on the card being built
	// radius is the corner of the card being built, where it is not 14.
	radius float32
}

// A settingRow is a row of a setting, as it says it.
type settingRow struct {
	label, desc string
	tip         string // said in full as the pointer is over the ⓘ
	warn        bool   // its desc is a word of caution
	badge       string // a word on a capsule beside its label, as 未开放
	sub         bool   // it belongs to the row above it
	keep        bool   // its desc says how things stand: shown whatever the kit
	opens       *rowOpens
}

// rowOpens is a row that opens what is under it, all of it a button, as
// a disclosure's row in System Settings: its chevron turns as it opens.
type rowOpens struct {
	key, name string // name is what it is called, as 管理台历内容
	open      bool
	toggle    func()
	hovered   bool        // whether the pointer is over it
	lit       style.Color // its light under the pointer
	at        ui.Rect     // where it is in the window, for what it opens to grow out of
}

func (k *settingsKit) match(texts ...string) bool {
	if k.query == "" {
		return true
	}
	for _, t := range texts {
		if strings.Contains(strings.ToLower(t), k.query) {
			return true
		}
	}
	return false
}

// count runs rows as a probe, saying how many match.
func (k *settingsKit) count(rows func()) int {
	probe, hits := k.probe, k.hits
	k.probe, k.hits = true, 0
	rows()
	n := k.hits
	k.probe, k.hits = probe, hits
	return n
}

// group is a titled card of rows. A search matching its title shows all of
// them.
func (k *settingsKit) group(title string, rows func()) {
	panicStub()
}

// cardColors are the fill and edge of a card on the settings' pane.
func (a *app) cardColors() (fill, edge style.Color) {
	if a.pal.dark {
		return white.Alpha(0.05), white.Alpha(0.09)
	}
	return white.Alpha(0.6), style.RGBA(0, 0, 0, 0.07)
}

func (k *settingsKit) card(rows func()) {
	panicStub()
}

// stateRow is a row whose desc says how things stand, not what it is.
func (k *settingsKit) stateRow(label, desc string, control func()) {
	k.rowOf(settingRow{label: label, desc: desc, keep: true}, control)
}

// row is a setting and its control.
func (k *settingsKit) row(label, desc string, control func()) {
	k.rowOf(settingRow{label: label, desc: desc}, control)
}

// sub is a setting of the one above it, shown while that one is on.
func (k *settingsKit) sub(label, desc string, on bool, control func()) {
	if !on && !k.searching {
		return
	}
	k.rowOf(settingRow{label: label, desc: desc, sub: true}, control)
}

func (k *settingsKit) rowOf(r settingRow, control func()) {
	panicStub()
}

// subIndent is how far in a sub-row stands from the row it belongs to.
const subIndent = 18

// plainRow is a row as the settings have them: its name, and its
// control at the end of the line; under its name what it has to say
// only if that is a caution or how things stand, or while searching,
// where it may be what was found.
func (k *settingsKit) plainRow(r settingRow, first bool, control func()) {
	panicStub()
}

// infoTip is an ⓘ that says tip as the pointer is over it.
func infoTip(tip string, ink paneInk) {
	ui.Box().Key("tip").Style(style.Width(16), style.Height(16), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Tooltip(tip).Label(tip).Children(func() {
		// TODO(mygo 1.0): .TextColor(ink.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconInfo).Style(style.Width(14), style.Height(14), style.TextColor(ink.faint))
	})
}

// block is a part of a card that is not a row, found by words.
func (k *settingsKit) block(words string, fn func()) {
	if !k.match(words) {
		return
	}
	if k.probe {
		k.hits++
		return
	}
	k.rows++
	fn()
}

// button is an action of the settings: its words, with no capsule round
// them, in the text's color, the accent kept for what is on or chosen;
// grey, red under the pointer, for one that takes
// something away (danger). A row has one control: a switch, a value with
// its ⌄ (choose, menu) or this.
func (k *settingsKit) button(key any, label string, icon *ui.SVG, disabled, danger bool) ui.Element {
	// TODO(mygo 1.0): settingAction reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
	b := settingAction(k.ink, k.ink.text, label, icon, disabled, danger)
	b.OnClick(func() {
		k.a.pressedFrom(b, 14) // what it opens flies out of it
	})
	return b
}

// settingAction is an action of the settings' rows (settingsKit.button), its
// words in color. Of the icons only two show: a + before them, and the arrow
// out after them.
func settingAction(ink paneInk, color style.Color, label string, icon *ui.SVG, disabled, danger bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// back is the way back from a page within a category, over its title.
func (k *settingsKit) back(key, to string, run func()) {
	panicStub()
}

// pick is a segmented control, for a choice of two or three short words
// (four characters at most, no membership tag): the rest are a value and
// its ⌄ (choose). It reports a change.
func (k *settingsKit) pick(key, label string, i *int, labels ...string) bool {
	panicStub()
	var r0 bool
	return r0
}

// pickTips is pick with each of labels explained, as the pointer rests on
// it, by its tip.
func (k *settingsKit) pickTips(key string, i *int, tips []string, labels ...string) bool {
	panicStub()
	var r0 bool
	return r0
}

// pickIcons is pick of icons, named by labels, as 外观's sun, moon and
// screen.
func (k *settingsKit) pickIcons(key string, i *int, icons []*ui.SVG, labels ...string) bool {
	panicStub()
	var r0 bool
	return r0
}

// menu is a value with what can be done with it, as a folder's path: its
// ⌄ opens the actions, run with the one chosen.
func (k *settingsKit) menu(key, label, value string, actions []string, run func(i int)) {
	panicStub()
}

// confirm is an action that takes something away for good, as 清除: asked
// once, it asks again, red, for a few seconds, and does it only then.
func (k *settingsKit) confirm(key, label string, disabled bool, run func()) {
	panicStub()
}

// addRow is a row that adds to the list over it, all of it a button: a +
// and its words, at the start of the line.
func (k *settingsKit) addRow(key, label string, run func()) {
	panicStub()
}

func settingButton(ink paneInk, label string, icon *ui.SVG, disabled, danger bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// choose is a select of a setting among labels, calling pick with the one
// chosen.
func (k *settingsKit) choose(key, label, chosen string, labels []string, pick func(i int)) {
	panicStub()
}

// chooseLevel is choose for levels of audio, each marked with the membership
// it needs.
func (k *settingsKit) chooseLevel(key, label, chosen string, labels []string, needs []*music.Needs, pick func(i int)) {
	panicStub()
}

// toggle is the switch of a setting, calling then as it changes.
func (k *settingsKit) toggle(key, label string, on *bool, disabled bool, then func()) {
	panicStub()
}

// settingsBody shows one category, keeping its scroll position between
// visits, or while the listener searches, what matches in all of them.
func (a *app) settingsBody() {
	panicStub()
}

// settingsPage is the groups of a category.
func (a *app) settingsPage(k *settingsKit, category settingsCategory) {
	switch category {
	case settingsAccount:
		if installedSource(accountSource()) {
			a.settingsAccountPage(k)
		}
	case settingsPlayback:
		a.settingsPlaybackPage(k)
	case settingsNowPlaying:
		a.settingsNowPlayingPage(k)
	case settingsLyrics:
		a.settingsLyricsPage(k)
	case settingsAppearance:
		a.settingsAppearancePage(k)
	case settingsHome:
		a.settingsHomePage(k)
	case settingsStorage:
		a.settingsStoragePage(k)
	case settingsShortcuts:
		a.settingsShortcutsPage(k)
	case settingsSystem:
		a.settingsSystemPage(k)
	case settingsPlugins:
		a.settingsPluginsPage(k)
	case settingsAbout:
		a.settingsAboutPage(k)
	}
	a.pluginSettingsOn(k, category)
}

// scrobbleRow is whether the plays count on NetEase, under the account.
func (a *app) scrobbleRow(k *settingsKit) {
	panicStub()
}

// scaleChoices are sizes of lyrics, from small to large, in tenths.
func scaleChoices(from, to int) (labels []string, values []float64) {
	for v := from; v <= to; v += 10 {
		labels = append(labels, fmt.Sprintf("%d%%", v))
		values = append(values, float64(v)/100)
	}
	return labels, values
}

// scaleLabel names a size of scaleChoices, 0 being 1.
func scaleLabel(v float64) string {
	if v <= 0 {
		v = 1
	}
	return fmt.Sprintf("%d%%", int(math.Round(v*10))*10)
}

// themeRows choose the theme, its colors, what the window is made of and
// the app's icon.
func (a *app) themeRows(k *settingsKit) {
	panicStub()
}

// accentSwatch is a swatch of the accent row: a round of 22, filled by
// fill, ringed 3 out while it is chosen and lifting a little under the
// pointer. It reports a click.
func (a *app) accentSwatch(ink paneInk, label string, on bool, fill func(dot ui.Element)) bool {
	panicStub()
	var r0 bool
	return r0
}

// iconSwatch is a preview of an app icon: the icon at 26, ringed while it
// is chosen and lifting a little under the pointer, or a plus where there
// is no picture yet. It reports a click.
func (a *app) iconSwatch(ink paneInk, label, tip string, on bool, bmp *ui.Bitmap) bool {
	panicStub()
	var r0 bool
	return r0
}

// shortPath is a folder as a row's value says it: its last two names, the
// whole of it in the row's tooltip and its menu.
func shortPath(dir string) string {
	var parts []string
	for _, p := range strings.FieldsFunc(filepath.Clean(dir), func(r rune) bool { return r == '\\' || r == '/' }) {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if n := len(parts); n > 2 {
		parts = parts[n-2:]
	}
	return strings.Join(parts, " › ")
}

// cacheAmount says n bytes as the cache rows do: 76 MB, 1.2 GB, 2 GB.
func cacheAmount(n int64) string {
	if n >= 1<<30 {
		if g := float64(n) / (1 << 30); g == math.Trunc(g) {
			return fmt.Sprintf("%d GB", int(g))
		} else {
			return fmt.Sprintf("%.1f GB", g)
		}
	}
	return fmt.Sprintf("%d MB", max(n, 0)>>20)
}

// settingSlider is a slider of a setting, from 0 to 1, with how far it is
// said beside it. It keeps the settings as the pointer lets go, rather than
// at each step of a drag.
func (a *app) settingSlider(label string, v *float64, on bool, ink paneInk) {
	panicStub()
}

// searching reports whether the settings show what a search found.
func (v *settingsView) searching() bool { return strings.TrimSpace(v.query) != "" }

// neteaseLevels says whether source's songs play at NetEase's levels, by
// Settings.Quality: its own, and those of no other source.
func neteaseLevels(source string) bool {
	return source == music.NetEase || source == music.Local || source == ""
}

// levelsOf are the levels source's songs may play at, the lowest first, as
// it names them: none for a source not installed, or that streams nothing.
// NetEase's are Cloudy's own, needing the memberships its plugin names.
func levelsOf(source string) []music.Quality {
	if neteaseLevels(source) {
		source = music.NetEase
	}
	src, err := sources.Of(music.Ref{Source: source})
	var theirs []music.Quality
	if err == nil && src.Can("stream") {
		theirs = slices.Clone(src.Info().Qualities)
		for i, q := range theirs {
			if q.Needs != nil && strings.TrimSpace(q.Needs.Label) == "" {
				theirs[i].Needs = nil
			}
		}
	}
	if source != music.NetEase {
		return theirs
	}
	named := slices.ContainsFunc(theirs, func(q music.Quality) bool { return q.Needs != nil })
	qs := make([]music.Quality, len(qualityLevels))
	for i, q := range qualityLevels {
		qs[i] = music.Quality{ID: q.level, Label: q.label, Needs: neteaseNeeds(q.level)}
		if named {
			at := slices.IndexFunc(theirs, func(t music.Quality) bool { return t.ID == q.level })
			if at >= 0 {
				qs[i].Needs = theirs[at].Needs
			}
		}
	}
	return qs
}

// qualityFor is the level to stream source's songs at: the one the listener
// picked for it, or for a source other than NetEase the middle of the
// levels it offers until they do.
func (a *app) qualityFor(source string) string {
	if neteaseLevels(source) {
		return a.settings.Quality
	}
	if q := a.settings.SourceQuality[source]; q != "" {
		return q
	}
	src, err := sources.Of(music.Ref{Source: source})
	if err != nil {
		return ""
	}
	qs := src.Info().Qualities
	if len(qs) == 0 {
		return ""
	}
	return qs[len(qs)/2].ID
}
