package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The albums of a list of songs sorted by album, a playlist's, the local
// music's, the downloads', those played lately…, can show as a grid of
// their covers, as the albums of the listener's own page do, rather than
// as one long list (settings.AlbumGrid). A cover opens its album's songs,
// the list kept to it, and the chip of the album index goes back to the
// grid. Switching keeps the albums in view where they were, and the new
// view comes in over a moment rather than at once.

// albumGridShown reports whether the songs of this page show as a grid of
// their albums now: sorted by album, no album chosen, and the listener
// asked for it.
func (a *app) albumGridShown() bool {
	v := &a.plView
	return a.settings.AlbumGrid && a.albumGridPage() && v.sort == sortAlbum && v.album == "" && len(v.all) > 1 && !a.rowsBatchActive()
}

// albumGridPage reports whether this page can show its albums as a grid:
// any list of songs but an album's own.
func (a *app) albumGridPage() bool {
	return a.route.page != pageAlbum
}

// switchView shows the albums as a grid, or their songs as a list, keeping
// the album at the top of the view at the top of the other.
func (a *app) switchView(grid bool) {
	v := &a.plView
	first, _ := a.trackList.Visible()
	row := 0
	cols := max(1, a.more.gridCols)
	if grid {
		// From the list: the album of the row at the top, as a line of cards.
		if first >= 1 {
			g := 0
			for k, r := range a.groupRow {
				if r <= first {
					g = k
				}
			}
			row = 1 + g/cols
		}
	} else if first >= 1 && len(v.groups) > 0 {
		// From the grid: the first album of the line at the top, by its title.
		g := min((first-1)*cols, len(v.groups)-1)
		row = 1 + v.groups[g].start + g
	}
	a.settings.AlbumGrid = grid
	a.changed()
	a.more.switchedAt, a.more.slideX = time.Now(), 0
	if row > 0 {
		a.trackList.ScrollTo(row, s.Start)
	}
	a.redraw()
}

// slideIn slides in a row of the list just switched to, as a page of a
// switch does: the grid from the right, where its button is, and the songs
// from the left, fading in as they come.
func (a *app) slideIn(e ui.Element, grid bool) {
	panicStub()
}

// viewSlide is how the rows slide in as the view switches.
var viewSlide = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.08}}

// albumViewSwitch switches the albums of a list sorted by album between the
// list and the grid: two icons in a track, the one chosen raised on a
// capsule that slides to the other as it changes, as the segmented
// controls of the settings do.
func (a *app) albumViewSwitch() {
	panicStub()
}

// albumGridLine is a line of the grid of albums: the cards of groups from
// line×cols on.
func (a *app) albumGridLine(line, cols int, groups []albumGroup, tracks []music.Track) {
	ui.Box().Key(line).Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.GapX(20), s.Padding(0, 12, 28, 12)).Children(func() {
		for k := line * cols; k < min(len(groups), (line+1)*cols); k++ {
			// TODO(mygo 1.0): albumGroupCard no longer takes a context: give the key to the element it makes with .Key
			a.albumGroupCard(groups[k], tracks)
		}
	})
}

// albumGroupCard is an album of the listener's songs as a card: its cover,
// lifting under the pointer, a button over it playing the album, and its
// name and what it holds. A click shows its songs.
func (a *app) albumGroupCard(g albumGroup, tracks []music.Track) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

var (
	iconViewList = strokeIcon(`<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M3.5 6h.01"/><path d="M3.5 12h.01"/><path d="M3.5 18h.01"/>`)
	iconViewGrid = strokeIcon(`<rect x="3.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.8"/>`)
)

// capsuleGlide is how long the capsule of the list/grid switch glides.
const capsuleGlide = 300 * time.Millisecond
