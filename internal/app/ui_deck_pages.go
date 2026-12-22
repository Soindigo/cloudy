package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The pages of the home page's calendar beyond the daily card and 风格推荐:
// the personal FM, playing there; 私人雷达, with the other radars beside
// it; and 听歌周报, the songs played most in the last seven days. Which of
// them the calendar holds, and in what order, the listener picks, in the
// settings or under the bookmarks at the calendar's side.

// deckAll is every page the calendar may hold, in the order it holds them
// unless the listener orders them otherwise.
var deckAll = []deckPage{deckDaily, deckStyle, deckRadar, deckFM, deckWeek}

// deckID names a page in the settings.
func deckID(pg deckPage) string {
	return [...]string{"daily", "style", "fm", "radar", "week"}[pg]
}

// deckName names a page, for the strip that flips to it and the settings.
func deckName(pg deckPage) string {
	return [...]string{"每日推荐", "风格推荐", "私人 FM", "私人雷达", "听歌周报"}[pg]
}

// deckShort is a page's name on its bookmark, two characters, one over
// the other.
func deckShort(pg deckPage) string {
	return [...]string{"日推", "风格", "FM", "雷达", "周报"}[pg]
}

// deckOrder is the pages in the order the listener put them in, those
// they never placed after, as deckAll has them.
func (s *settings) deckOrder() []deckPage {
	var order []deckPage
	for _, id := range s.DeckOrder {
		for _, pg := range deckAll {
			if deckID(pg) == id && !slices.Contains(order, pg) {
				order = append(order, pg)
			}
		}
	}
	for _, pg := range deckAll {
		if !slices.Contains(order, pg) {
			order = append(order, pg)
		}
	}
	return order
}

// deckOn reports whether the calendar holds pg.
func (s *settings) deckOn(pg deckPage) bool {
	return !slices.Contains(s.DeckOff, deckID(pg))
}

// deckRemove takes pg out of the calendar, keeping one page in it at
// least.
func (a *app) deckRemove(pg deckPage) {
	s := &a.settings
	if !s.deckOn(pg) || len(a.deckKept()) <= 1 {
		return
	}
	s.DeckOff = append(s.DeckOff, deckID(pg))
	a.changed()
}

// deckAdd puts pg back in the calendar, after the pages in it.
func (a *app) deckAdd(pg deckPage) {
	s := &a.settings
	if s.deckOn(pg) {
		return
	}
	s.DeckOff = slices.DeleteFunc(s.DeckOff, func(id string) bool { return id == deckID(pg) })
	kept := a.deckKept()
	order := slices.DeleteFunc(s.deckOrder(), func(p deckPage) bool { return p == pg })
	at := 0
	for i, p := range order {
		if slices.Contains(kept, p) {
			at = i + 1
		}
	}
	a.deckSetOrder(slices.Insert(order, at, pg))
}

// deckKept is the pages the calendar keeps, in their order.
func (a *app) deckKept() []deckPage {
	var kept []deckPage
	for _, pg := range a.settings.deckOrder() {
		if a.settings.deckOn(pg) {
			kept = append(kept, pg)
		}
	}
	return kept
}

// deckSetOrder keeps order as the calendar's.
func (a *app) deckSetOrder(order []deckPage) {
	ids := make([]string, len(order))
	for k, p := range order {
		ids[k] = deckID(p)
	}
	a.settings.DeckOrder = ids
	a.changed()
}

// deckHas reports whether pg has what it shows.
func (a *app) deckHas(pg deckPage) bool {
	switch pg {
	case deckDaily:
		return accountExtensions().Discover != nil && len(a.daily) > 0
	case deckStyle:
		return a.profile != nil && accountExtensions().Discover != nil && a.styleCardShown()
	case deckFM:
		return a.profile != nil && accountExtensions().Radio != nil
	case deckRadar:
		return a.profile != nil && accountExtensions().Discover != nil && hasRadars()
	case deckWeek:
		if a.profile == nil {
			return false
		}
		r, _ := a.deckWeekReport(time.Now())
		return len(r.songs) > 0
	}
	return false
}

// deckCover is the cover whose colors a page takes, if it has one yet.
func (a *app) deckCover(pg deckPage) string {
	switch pg {
	case deckDaily:
		if len(a.daily) > 0 {
			return a.daily[0].Album.ImageURL
		}
	case deckStyle:
		return styleCover(a.style.songs.Tracks)
	case deckFM:
		if tr := a.fmPlaying(); tr != nil {
			return tr.Album.ImageURL
		}
	case deckRadar:
		return a.radarCover(radars[0])
	case deckWeek:
		if r, _ := a.deckWeekReport(time.Now()); len(r.songs) > 0 {
			return r.songs[0].Track.Album.ImageURL
		}
	}
	return ""
}

// deckTint is a page's color, for its bookmark: as its card's.
func (a *app) deckTint(pg deckPage) mygostyle.Color {
	var art *artwork
	if url := a.deckCover(pg); url != "" {
		art = a.art.get(sizedImage(url, 600), true)
	}
	_, rich, _ := deckColors(art, a.pageTone())
	return rich
}

// deckInner is how wide the calendar's pages are.
func (a *app) deckInner() float32 {
	panicStub()
	var r0 float32
	return r0
}

// deckSheet is a page of the calendar laid out as the daily card is: a
// card as tall, in the colors of cover, words at the left and side at the
// right; clicked, it opens what open opens, if anything. Lying under
// another page (back), it keeps still and takes no pointer.
func (a *app) deckSheet(pg deckPage, back bool, cover string, open func(), words func(), side func(hovered bool)) {
	panicStub()
}

// deckLabel is the small line over a page's title: an icon and words.
func deckLabel(icon *ui.SVG, words string) {
	ui.Row().Style(mygostyle.Gap(6), mygostyle.Align(mygostyle.Center), mygostyle.TextColor(white.Alpha(0.66))).Children(func() {
		ui.Icon(icon).Style(mygostyle.Width(13), mygostyle.Height(13))
		ui.Text(words).Style(mygostyle.FontSize(12), mygostyle.FontWeight(600), mygostyle.LetterSpacing(0.3), mygostyle.MaxLines(1))
	})
}

// deckTitle is a page's title, as large as the daily card's.
func deckTitle(words string) {
	ui.Text(words).Style(mygostyle.FontSize(32), mygostyle.FontWeight(800), mygostyle.LetterSpacing(-0.8), mygostyle.LineHeight(1.15), mygostyle.MaxLines(1))
}

// deckCoverArt is a cover at the right of a page, large, or an icon in its
// place while there is none.
func (a *app) deckCoverArt(key, url string, icon *ui.SVG, hovered bool, size float32) {
	panicStub()
}

// fmPlaying is the song the personal FM plays, if it plays.
func (a *app) fmPlaying() *music.Track {
	radio := a.pl.Radio()
	if strings.HasPrefix(radio, "fm:") || isRoam(radio) {
		return a.pl.Current()
	}
	return nil
}

// fmSheet is the personal FM's page: what it plays, with its controls, or
// a button that starts it. The rest of it opens the FM's page.
func (a *app) fmSheet(back bool) {
	panicStub()
}

// radarSheet is 私人雷达's page: the day's title NetEase gave it and a
// button that plays it, the other radars beside it on wide pages, each
// opening its playlist. The rest of it opens 私人雷达's playlist.
func (a *app) radarSheet(back bool) {
	panicStub()
}

// deckTabs are the calendar's bookmarks, at its right: one a page, the
// front page's out the farthest and lit, each flipping to its page when
// clicked, the pages before it flipping by in turn; and one under them
// that opens what the calendar holds.
func (a *app) deckTabs(pages []deckPage) {
	panicStub()
}

// deckDesc says what a page shows.
func deckDesc(pg deckPage) string {
	return [...]string{"今天的 30 首推荐", "按你选的风格挑选", "无尽推荐，直接在首页收听", "每天更新的雷达歌单", "最近 7 天听得最多的歌"}[pg]
}

// drawer builds fn under what comes before it while open, growing into
// view as it opens and shrinking away as it closes, clipped.
func drawer(open func() bool, fn func()) {
	when(open, func() {
		ui.Column().Style(s.Shrink(0), s.Overflow(s.Clip), s.Enter(s.Opacity(0), s.Collapse(true)), s.Exit(s.Opacity(0), s.Collapse(true)),
			ui.Animate(&ui.Transition{Opacity: true, Size: true, Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut}})).Children(fn)
	})
}

// deckSort is a page of the calendar dragged to a new place in the
// drawer of what it holds: which, and how far it was dragged.
type deckSort struct {
	pg       deckPage
	dragging bool
	dy       float32
}

// The rows of the drawer of what the calendar holds.
const (
	deckRowH   = 50
	deckRowGap = 6
	// deckCaptionH is the room of 可添加 over the pages taken out.
	deckCaptionH = 30
	// deckSwapRide is how long a page taken out or added back rides over
	// the rows, lifted, on its way.
	deckSwapRide = 420 * time.Millisecond
)

// deckSwap is the page last taken out of the calendar or added back, and
// when, in the drawer of what it holds.
type deckSwap struct {
	pg deckPage
	at time.Time
}

// deckManager is what the calendar holds: the pages it keeps, in their
// order, each dragged by its row to a new place, the others making room,
// each with a button that takes it out, the last one staying; and the
// pages taken out, each with a button that adds it back after the rest.
func (a *app) deckManager(ink paneInk) {
	panicStub()
}

// deckReorder keeps kept as the order of the pages the calendar keeps, those
// taken out where they were.
func (a *app) deckReorder(kept []deckPage) {
	order := a.settings.deckOrder()
	k := 0
	for i, pg := range order {
		if a.settings.deckOn(pg) {
			order[i] = kept[k]
			k++
		}
	}
	a.deckSetOrder(order)
}

// deckSummary names the pages the calendar keeps, in their order.
func (a *app) deckSummary() string {
	kept := a.deckKept()
	names := make([]string, len(kept))
	for i, pg := range kept {
		names[i] = deckShort(pg)
	}
	return fmt.Sprintf("%d 页：%s", len(kept), strings.Join(names, " · "))
}

// deckSettings is the calendar's group in the settings: a row naming what
// it holds, whose button opens a drawer under it to change that.
func (a *app) deckSettings(k *settingsKit) {
	panicStub()
}

// deckEditPane is what the calendar holds, in a pane that grows out of the
// bookmark under its bookmarks, up and to the left, over the calendar's
// right side: the bookmarks stay in view beside it, in the order its rows
// are dragged to. It floats, as the queue does, rather than open a drawer
// under the calendar that left the page empty to its left.
func (a *app) deckEditPane(from ui.Element) {
	panicStub()
}

// fmModeRow is the FM's label with its modes beside it, 推荐, 熟悉 and
// 探索, the one chosen lit, as the FM's page has them: choosing one while
// the FM plays tunes it anew; else the next start plays it. While a style
// roams in its place, none is lit.
func (a *app) fmModeRow() {
	panicStub()
}
