package app

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

const sidePlaylistGap = 4

type mineSidebar struct {
	expanded   *bool  // nil follows the sidebar setting
	revealMore bool   // keep the footer in view when it moves up on collapse
	drag       string // playlist ID, "" when idle
	released   bool
	// moved is how far the pointer moved the dragged one down since it
	// took hold of it, scroll0 where the sidebar was scrolled then; to is
	// the place it would go to, as of the last frame.
	moved   float32
	scroll0 float32
	to      int
}

// sideRowPlace is where a row of the listener's playlists was laid out
// last, and in which order of them, for it to glide from there as the
// order changes rather than jump (as songs do in a playlist, trackRowShift).
type sideRowPlace struct {
	top   float32
	order uint64
}

// sideRowShift is how far row, laid out at top in the order order, is moved
// off its place: part of a row's step, to make room for one dragged past
// it, gliding there; after the order changed, from where it showed to its
// new place. One in the hand (follow) is where the pointer has it.
func (a *app) sideRowShift(row ui.Element, top, part float32, order uint64, follow bool) float32 {
	panicStub()
	var r0 float32
	return r0
}

// sideOrderPrint tells one order of playlists from another.
func sideOrderPrint(lists []music.Playlist) uint64 {
	h := uint64(14695981039346656037)
	for _, pl := range lists {
		for i := 0; i < len(pl.ID); i++ {
			h = (h ^ uint64(pl.ID[i])) * 1099511628211
		}
		h = (h ^ 0xff) * 1099511628211
	}
	return h
}

// orderedMine keeps the sidebar's local order independent of the main page.
func (a *app) orderedMine(lists []music.Playlist) []music.Playlist {
	if a.profile == nil {
		return lists
	}
	if a.settings.SidebarRecent {
		return a.recentMine(lists)
	}
	order := a.settings.SidebarPlaylistOrder[a.uid()]
	if len(order) == 0 {
		return lists
	}
	// The settings keep the order by NetEase's numbers, as they did
	// before there were other sources.
	byID := make(map[string]music.Playlist, len(lists))
	out := make([]music.Playlist, 0, len(lists))
	for _, pl := range lists {
		if pl.Fixed {
			out = append(out, pl)
		} else {
			byID[pl.ID] = pl
		}
	}
	for _, n := range order {
		id := strconv.FormatInt(n, 10)
		if pl, ok := byID[id]; ok {
			out = append(out, pl)
			delete(byID, id)
		}
	}
	for _, pl := range lists {
		if _, ok := byID[pl.ID]; ok {
			out = append(out, pl)
		}
	}
	return out
}

func (a *app) minePlaylistRows(rows ui.Element, lists []music.Playlist) {
	lists = a.orderedMine(lists)
	expanded := a.settings.SidebarAll
	if a.mineSidebar.expanded != nil {
		expanded = *a.mineSidebar.expanded
	}
	shown := len(lists)
	if !expanded {
		shown = min(shown, sidebarShown)
	}
	first := 0
	for first < shown && lists[first].Fixed {
		first++
	}
	// The one dragged lifts off the list and follows the pointer; those it
	// passes make room for it, as songs do in a playlist; let go, it
	// settles into that room (ui_song_drag.go).
	d := &a.mineSidebar
	step := a.side().row + sidePlaylistGap
	from, dy := -1, float32(0)
	d.to = -1
	if d.drag != "" && a.profile != nil && shown-first > 1 {
		from = slices.IndexFunc(lists[:shown], func(pl music.Playlist) bool { return pl.ID == d.drag })
	}
	if from >= first {
		dy = a.mineDragAt(from, first, shown, step)
	} else {
		from = -1
	}
	order := sideOrderPrint(lists[:shown])
	for i := range shown {
		sortable := a.profile != nil && shown-first > 1 && !lists[i].Fixed && !a.settings.SidebarRecent
		if i == from {
			// Its room, where it lifted off.
			// TODO(mygo 1.0): .Height(a.side().row) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("lifted-room").Style(s.Height(a.side().row))
			continue
		}
		part := float32(0)
		switch {
		case from < 0:
		case from < i && i <= d.to:
			part = -step
		case d.to <= i && i < from:
			part = step
		}
		a.minePlaylistRow(&lists[i], sortable, float32(i)*step, part, order, false)
	}
	if from >= 0 {
		// Last, to show over those it passes.
		a.minePlaylistRow(&lists[from], true, float32(from)*step, dy, order, true)
	}
	if len(lists) > sidebarShown {
		a.minePlaylistFooter(len(lists), expanded)
	}
	a.finishMinePlaylistDrag(rows, lists, first, shown)
}

// mineDragAt notes where the playlist dragged, listed at from, would go
// among first to shown, rows step apart, as the pointer over rows has it,
// and returns how far it is off its place: as far as the pointer moved
// since it took hold of it, along the list, no further than its ends.
func (a *app) mineDragAt(from, first, shown int, step float32) float32 {
	panicStub()
	var r0 float32
	return r0
}

// minePlaylistRow is a row of the listener's own playlists in the sidebar,
// laid out at top, moved part off it; lifted, out of the list's flow and
// in the pointer's hand, on a pane over the rows it passes.
func (a *app) minePlaylistRow(pl *music.Playlist, sortable bool, top, part float32, order uint64, lifted bool) {
	panicStub()
}

func (a *app) minePlaylistFooter(total int, expanded bool) {
	panicStub()
}

func (a *app) minePlaylistGrip(pl *music.Playlist, button ui.Element) {
	panicStub()
}

func (a *app) finishMinePlaylistDrag(rows ui.Element, lists []music.Playlist, first, shown int) {
	panicStub()
}

func (a *app) keepMinePlaylistOrder(lists []music.Playlist, from, to int) {
	order := make([]int64, len(lists))
	for i, pl := range lists {
		order[i] = neteaseNum(pl.ID)
	}
	id := order[from]
	order = slices.Insert(slices.Delete(order, from, from+1), to, id)
	if a.settings.SidebarPlaylistOrder == nil {
		a.settings.SidebarPlaylistOrder = make(map[int64][]int64)
	}
	a.settings.SidebarPlaylistOrder[a.uid()] = order
	if a.settings.save() != nil {
		a.say("sidebar-playlist-order", "未能保存侧栏歌单顺序")
	}
}

// recentMine is lists by when each was last played on this computer, the
// latest first (#195): the one the queue plays now, then those left, as
// where each was left says (resume.go); those never played after, in their
// own order. 我喜欢的音乐 stays at the top.
func (a *app) recentMine(lists []music.Playlist) []music.Playlist {
	a.loadResume()
	r := &a.resume
	when := func(pl music.Playlist) int64 {
		id := listRef(&pl)
		if id == r.from && !r.from.IsZero() {
			return math.MaxInt64
		}
		return r.spots[id].When
	}
	out := slices.Clone(lists)
	slices.SortStableFunc(out, func(x, y music.Playlist) int {
		if lx, ly := x.Fixed, y.Fixed; lx != ly {
			if lx {
				return -1
			}
			return 1
		}
		return cmp.Compare(when(y), when(x))
	})
	return out
}
