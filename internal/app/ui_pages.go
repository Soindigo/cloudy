package app

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

const pagePad = 40

// columns returns how many cards of at least min DIPs fit across the page.
func (a *app) columns(min float32) int {
	inner := a.pageWidth() - 2*pagePad
	return max(2, int((inner+20)/(min+20)))
}

func (a *app) heading(title, sub string) {
	ui.Column().Style(style.Gap(4), style.Margin(0, 0, 18, 0)).Children(func() {
		if sub != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sub).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(a.pal.muted), style.LetterSpacing(0.4))
		}
		ui.Text(title).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.6))
	})
}

func (a *app) section(title string) ui.Element {
	return ui.Text(title).Style(style.FontSize(19), style.FontWeight(700), style.LetterSpacing(-0.3), style.Margin(34, 0, 14, 0))
}

// sectionLarge is a section's title where the page turns on it, as the FM
// page does on heart mode and on roaming a style: set larger than the
// sections that only list things.
func (a *app) sectionLarge(title string) ui.Element {
	return ui.Text(title).Style(style.FontSize(24), style.FontWeight(700), style.LetterSpacing(-0.4), style.Margin(38, 0, 16, 0))
}

func (a *app) homePage() {
	panicStub()
}

// mainHome is the home page where no source picks songs and playlists, as
// a main source without Cloudy's discover: the listener's playlists there.
func (a *app) mainHome() {
	panicStub()
}

func weekday(t time.Time) string {
	return [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[t.Weekday()]
}

func (a *app) chartsPage() {
	panicStub()
}

// listCard is playlistCard of a playlist at ref.
func (a *app) listCard(ref music.Ref, pl *music.Playlist) {
	if a.coverCard(pl.Name, a.playlistCover(ref, pl), pl.PlayCount, pl.Updates, func() { a.loadPlaylist(ref, true) }) {
		a.open(route{page: pagePlaylist, ref: ref})
	}
}

// playlistCard is a square cover with the playlist's name below: it lifts
// under the pointer, where a play button shows on it. The playlist is one
// the account's source picked.
func (a *app) playlistCard(pl *music.Playlist) {
	a.listCard(accountRef(pl.ID), pl)
}

// coverCard is a playlist's card, or a podcast's: its cover, with how many
// times it was played on it, over its name and a line under that. The
// button on the cover calls play; it reports whether the rest was clicked.
func (a *app) coverCard(name, cover string, playCount float64, sub string, play func()) bool {
	_, clicked := a.coverCardOf(name, cover, playCount, sub, play)
	return clicked
}

// coverCardOf is coverCard, with the card itself, for a menu of its own.
func (a *app) coverCardOf(name, cover string, playCount float64, sub string, play func()) (ui.Element, bool) {
	panicStub()
	var r0 ui.Element
	var r1 bool
	return r0, r1
}

// coverFill fills its parent with a cover, its corners rounded by radius.
// The cover rounds itself rather than its parent clipping it: a clip moved
// by a transform, as a card lifting under the pointer, is drawn on the CPU.
func (a *app) coverFill(url string, px int, radius float32) {
	a.coverFillBox(nil, url, px, 0, radius)
}

func (a *app) coverFillBox(key any, url string, px, fallbackPx int, radius float32) {
	panicStub()
}

// coverPlayButton plays a playlist or a podcast from its card, without
// opening it.
func (a *app) coverPlayButton(shown bool, play func()) {
	// TODO(mygo 1.0): coverPlay no longer takes a context: give the key to the element it makes with .Key
	b := a.coverPlay(shown, 38, "播放", false).Style(style.Position(style.Absolute), style.Bottom(10), style.Right(10))
	b.OnClick(func() {
		play()
	})
}

// coverPlayControl reveals the private message play button on keyboard focus.
func (a *app) coverPlayControl(shown bool, size float32, label string) ui.Element {
	return a.coverPlay(shown, size, label, true)
}

func (a *app) coverPlay(shown bool, size float32, label string, revealOnFocus bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// chartCard shows a chart of the account's source with its top three songs
// beside its cover.
func (a *app) chartCard(pl *music.Playlist) {
	panicStub()
}

func (a *app) playlistPage() {
	panicStub()
}

func (a *app) playlistHeader(ref music.Ref, pl *music.Playlist) {
	panicStub()
}

// trackRows lists tracks under a header, which scrolls with them; a click
// plays the list from the track clicked.
func (a *app) trackRows(tracks []music.Track, covers bool, header func(), footer ...func()) {
	a.trackRowsGrouped(tracks, nil, covers, header, footer...)
}

// trackRowsGrouped lists tracks as trackRows does, each of groups, the
// albums of a list sorted by album, under a title of its own.
func (a *app) trackRowsGrouped(tracks []music.Track, groups []albumGroup, covers bool, header func(), footer ...func()) {
	panicStub()
}

// listView keys the rows of a list apart as songs or as a grid of albums,
// and as the songs of an album opened.
type listView struct {
	grid  bool
	album string // the album opened (ui_album_open.go), or ""
}

// nowPlayingBars dance in the row of the track playing.
func (a *app) nowPlayingBars() {
	panicStub()
}
