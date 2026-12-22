package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The wall is searched from a field beside Now Playing's tabs, which grows
// out of its icon. What matches glows a little, each cover in its own color,
// and the rest dim where they are: the wall keeps its layout and the queue
// its songs. The wall goes to the first that matches, the arrows to the
// others, and Enter plays the one it is at (#214).

// TODO(mygo 1.0): ui.Element is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// wallFind is the search of the wall.
type wallFind struct {
	open  bool
	used  bool // opened since the wall showed: the covers have their glow
	query string
	box   ui.Element
	focus bool // the field is to take the focus as it is built
	at    int  // which of found the wall is at
	shown int  // the song the wall last went to, or -1
	// found are the songs of the queue that match, worked out again as what
	// they were found from changes.
	found []int
	hit   map[int]bool
	asked string
	first *music.Track
	n     int
}

const (
	wallFindWidth = 248
	wallDim       = 0.24 // how much of a cover that doesn't match shows
)

// finding reports whether covers are told apart by a search.
func (f *wallFind) finding() bool { return f.open && strings.TrimSpace(f.query) != "" }

// search works out which songs of queue match. A song the wall is at stays
// so as the query changes, while it matches.
func (f *wallFind) search(queue []music.Track) {
	q := strings.ToLower(strings.TrimSpace(f.query))
	var first *music.Track
	if len(queue) > 0 {
		first = &queue[0]
	}
	if q == f.asked && first == f.first && len(queue) == f.n {
		return
	}
	was := f.current()
	f.asked, f.first, f.n = q, first, len(queue)
	f.found, f.hit, f.at = nil, map[int]bool{}, 0
	if q == "" {
		return
	}
	for i := range queue {
		if strings.Contains(trackWords(&queue[i]), q) {
			if i == was {
				f.at = len(f.found)
			}
			f.found = append(f.found, i)
			f.hit[i] = true
		}
	}
}

// current is the song of the queue the wall is at, or -1.
func (f *wallFind) current() int {
	if f.at >= len(f.found) {
		return -1
	}
	return f.found[f.at]
}

// step goes to the next song that matches, or the one before, around.
func (f *wallFind) step(by int) {
	if n := len(f.found); n > 0 {
		f.at = (f.at + by + n) % n
	}
}

// openWallFind opens the search of the wall, or goes back to its field.
func (a *app) openWallFind() {
	f := &a.wallState.find
	if !f.open {
		*f = wallFind{box: f.box}
	}
	f.open, f.used, f.focus, f.shown = true, true, true, -1
	a.redraw()
}

// closeWallFind ends the search: the covers show as ever, where they are.
// What was searched for fades with the field as it goes.
func (a *app) closeWallFind() {
	f := &a.wallState.find
	f.open, f.focus, f.shown = false, false, -1
	a.redraw()
}

// playWallFound plays the song the wall is at, which ends the search.
func (a *app) playWallFound() {
	f := &a.wallState.find
	queue := a.pl.Queue()
	i := f.current()
	if i < 0 || i >= len(queue) {
		return
	}
	id := queue[i].Key()
	play := func(music.Track) {
		if q := a.pl.Queue(); i < len(q) && q[i].Key() == id {
			a.closeWallFind()
			a.pl.Jump(i)
		}
	}
	if queue[i].Unavailable {
		a.playGrey(queue, i, play)
		return
	}
	play(queue[i])
}

// wallFindField is the search of the wall, beside the tabs: an icon, out of
// which its field grows to the right.
func (a *app) wallFindField() {
	panicStub()
}

// wallGlow is the light behind the cover of tr, in its own color: there
// while the cover matches the search, brighter for the one the wall is at.
// It only fades, in frames that only paint.
func (a *app) wallGlow(tr *music.Track, match, at bool) {
	panicStub()
}

// wallFade is how covers dim, and light up.
func (a *app) wallFade() ui.Animation {
	if a.motion == motionOff {
		return ui.Animation{}
	}
	return ui.Animation{Duration: 280 * time.Millisecond, Ease: motionEase}
}
