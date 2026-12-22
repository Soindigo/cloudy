package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// An album of a list sorted by album — the local music's, the downloads',
// a playlist's — opens as a page of its own within the list, as the
// albums of the listener's own page open theirs: its cover flies from its
// card to the head of the page, its songs come in from the right, and
// going back (the button, the mouse's back button) shows the albums as
// they were, scrolled where they were, the cover flying back to its card.
// Before 1.3.2 the list was kept to the album in place, at once, the
// album index's chip turned into its name, and leaving it went to the top
// (a viewer, 1.3.1).

// albumOpen is the album the list is opened to, if one is.
func (a *app) albumOpen() (albumGroup, bool) {
	v := &a.plView
	if v.sort != sortAlbum || v.album == "" || !a.albumGridPage() || len(v.groups) != 1 || v.groups[0].key != v.album {
		return albumGroup{}, false
	}
	return v.groups[0], true
}

// openAlbum opens the album of key from the albums of the list, its cover
// flying from from, where its card shows it, if it is. It does so as the
// next frame builds the list (albumMoved): a click on a card comes while
// the list builds its rows, from the state it would swap.
func (a *app) openAlbum(key, cover string, from ui.Rect) {
	a.plView.move = &albumMove{key: key, cover: cover, from: from}
	a.redraw()
}

// closeAlbum goes back from the album open to the albums, as they were.
func (a *app) closeAlbum() {
	panicStub()
}

// An albumMove is an album to open, or with no key, the albums to go back
// to, as the list builds next.
type albumMove struct {
	key, cover string
	from       ui.Rect
}

// albumMoved opens or closes the album asked for, before the list builds.
// The list stays the same, its rows' contents keyed by the album
// (listView), so that the new come in over the old as a transition does,
// as the list and the grid switch; the albums come back scrolled to the
// row they showed at the top.
func (a *app) albumMoved(now time.Time) {
	v := &a.plView
	m := v.move
	if m == nil {
		return
	}
	v.move, v.indexOpen = nil, false
	switch {
	case m.key == v.album:
	case m.key != "":
		if v.album == "" {
			// The albums as they show, to come back to: the first row the
			// list counts is under the bar over it, the next at its top.
			if first, _ := a.trackList.Visible(); first > 0 {
				v.backRow = first + 1
			} else {
				v.backRow = 0
			}
		}
		v.album = m.key
		a.trackList.ScrollTo(0, s.Start)
		a.albumSlide(48, now)
		if m.cover != "" && m.from.W > 0 && a.motion == motionFull {
			a.flight = coverFlight{url: m.cover, from: m.from, rFrom: 14}
		}
	default:
		g, open := a.albumOpen()
		v.album = ""
		a.trackList.ScrollTo(max(0, v.backRow), s.Start)
		v.backRow = 0
		a.albumSlide(-48, now)
		if open && g.cover != "" && a.motion == motionFull && m.from.W > 0 {
			a.flight = coverFlight{url: g.cover, from: m.from, rTo: 14, back: true}
		}
	}
}

// albumSlide has the rows coming in slide from dx, as an album opens or
// closes.
func (a *app) albumSlide(dx float32, now time.Time) {
	a.more.switchedAt, a.more.slideX = now, dx
}

// albumHeadIn has e, the head of the list, come in as the rows do while an
// album opens or closes.
func (a *app) albumHeadIn(e ui.Element) {
	panicStub()
}

// albumHead heads the album open: back to the albums, its cover, name and
// what it holds, and what plays it.
func (a *app) albumHead(g albumGroup, tracks []music.Track) {
	panicStub()
}

// albumPageLabel names the button opening the album page of ref.
func albumPageLabel(ref music.Ref) string {
	if ref.Source != "" {
		return sourceName(ref.Source) + "专辑页"
	}
	return "专辑页"
}
