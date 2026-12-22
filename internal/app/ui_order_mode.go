package app

import (
	"github.com/nya-owo/cloudy/internal/music"
)

// The order mode of the listener's own playlist, from its three dots: its
// rows are there to be dragged, a press on one chooses it rather than plays
// it, and those chosen are dragged together. Each move is kept as it is made;
// 完成 or Escape only leaves.

// startOrder enters the order mode of playlist ref, its songs in view.
func (a *app) startOrder(ref music.Ref) {
	a.batch = batchSelection{on: true, order: true, playlist: ref, selected: map[music.TrackKey]bool{}}
	// In the playlist's own order, all of it.
	v := &a.plView
	v.sort, v.query, v.album = 0, "", ""
	a.orderGlide = 4
	a.redraw()
}

// ordering reports whether the order of playlist ref is being changed.
func (a *app) ordering(ref music.Ref) bool { return a.batch.order && a.batchActive(ref) }

// orderGlides brings the songs up under the window's top as the order mode
// begins at the head of the page, which leaves room for few of them. The
// list takes a scroll state a frame after it is given one, and says then
// where it is (listFloats).
func (a *app) orderGlides(top float32) {
	panicStub()
}

// songGrip is what a row is dragged by, as it shows: two columns of dots.
func songGrip(p palette, held bool) {
	panicStub()
}

// orderBar is the row over the player bar in the order mode: what to do, or
// how many are chosen, and 完成.
func (a *app) orderBar(pl *music.Playlist, foreground float32) {
	panicStub()
}
