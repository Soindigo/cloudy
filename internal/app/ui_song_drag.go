package app

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// A song dragged to another place in the listener's own playlist lifts off
// the list, on a pane washed in its cover's color, and the songs it passes
// make room for it, their numbers with them; let go, it settles into that
// room, and the pane with it. Of songs chosen, the one grabbed stands for
// all, the others' sheets under it.

const (
	songRowH = 54 // a song row's height
	// songLiftOut is how far the pane of a song lifted reaches out past its
	// row, on each side, and songLiftUp over and under it.
	songLiftOut, songLiftUp = 8, 1
)

// songDrag is the song being dragged, or settling where it was let go.
type songDrag struct {
	on       bool
	playlist music.Ref
	id       music.TrackKey   // the song grabbed
	ids      []music.TrackKey // all that move, in their order
	from     int              // where it was listed
	slot     int              // where it would be
	n        int              // counts drags, to start each card's motion anew
	y        float32          // the top of its card, in the window

	base        float32 // where the first song's row is, in the window, as it scrolls
	left, width float32 // where the rows are

	settling bool
	settleAt time.Time
	jumped   bool // the card's way to where it settles began
}

// moving reports whether the song is in the pointer's hand.
func (d *songDrag) moving() bool { return d.on && !d.settling }

// follow takes the drag of the list's rows as of its last frame: one that
// began, goes on, or was given up.
func (a *app) followSongDrag(pl *music.Playlist, tracks []music.Track, lowest float32) {
	panicStub()
}

// settle lets the song go where it is.
func (d *songDrag) settle() { d.settling, d.settleAt, d.jumped = true, time.Now(), false }

// dropSongs moves the songs dragged to where the one grabbed would be.
func (a *app) dropSongs(pl *music.Playlist, tracks []music.Track) {
	d := &a.songDrag
	if !d.moving() || d.playlist != a.route.ref || a.playlists[d.playlist] != pl {
		return
	}
	d.settle()
	if d.slot == d.from && len(d.ids) == 1 {
		return
	}
	// Before the first song from there on that stays.
	before, at := "", 0
	for _, tr := range tracks {
		if tr.Key() == d.id {
			continue
		}
		if at >= d.slot && !slices.Contains(d.ids, tr.Key()) {
			before = tr.ID
			break
		}
		at++
	}
	ids := make([]string, len(d.ids))
	for i, k := range d.ids {
		ids[i] = k.Ref.ID
	}
	a.moveSongs(d.playlist, ids, before)
}

// part is how many rows up or down the song listed at i moves to make room
// for the one dragged.
func (d *songDrag) part(i int) int {
	switch {
	case !d.moving() || i == d.from:
	case d.from < i && i <= d.slot:
		return -1
	case d.slot <= i && i < d.from:
		return 1
	}
	return 0
}

// goesAlong reports whether the song id moves with the one grabbed.
func (d *songDrag) goesAlong(id music.TrackKey) bool {
	return d.moving() && id != d.id && slices.Contains(d.ids, id)
}

// noteRow notes where the rows are, from row, the song's listed at i.
func (d *songDrag) noteRow(row ui.Element, i int) {
	if d.on && i == d.from && !d.settling {
		// Kept though it scrolled out of view.
		return
	}
	if r := row.LayoutBounds(); r.H > 0 {
		d.base, d.left, d.width = r.Y-float32(i)*songRowH, r.X, r.W
	}
}

// songCard shows the song dragged over the list, with cells, the columns of
// its row, the place in the list it is at, and how far it is lifted. The room
// between top and bottom is where the list shows.
func (a *app) songCard(pl *music.Playlist, tracks []music.Track, top, bottom float32, cells func(card ui.Element, tr *music.Track, at int, lift float32)) {
	panicStub()
}
