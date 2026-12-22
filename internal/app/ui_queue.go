package app

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"

	"github.com/nya-owo/cloudy/internal/music"
)

// queueLook is how the rows of the queue are colored: white over Now
// Playing, the pane's ink in the bar's popover.
type queueLook struct {
	text, head, artist, time s.Color
	on, hover, pill          s.Color
	dark                     bool // its menus go over dark
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// queueRows lists the songs to play, in the order they will, the one
// playing lit: a click plays one, a drag moves it, and the ✕ takes it out.
// list scrolls them; at is the row it last brought into view, -1 while
// they were not shown, for them to open at the song playing.
func (a *app) queueRows(list *trackListAt, at *int, look queueLook, rowH, coverSize float32) {
	panicStub()
}

// queueButton opens the queue from the player bar, in a pane over the
// page: the songs to play, the one playing in view.
func (a *app) queueButton(color s.Color, size float32) {
	panicStub()
}

// queueEmpty is the queue's pane with nothing queued: says so, and, signed
// in, lists the listener's own playlists, the liked songs first, each
// playing all its songs from the start when clicked.
func (a *app) queueEmpty(ink paneInk) {
	panicStub()
}

// ownLists is the listener's own playlists, the liked songs first, each
// with the name the queue shows it by.
func (a *app) ownLists() (lists []*music.Playlist, names []string) {
	if a.profile == nil {
		return nil, nil
	}
	for i := range a.mine {
		pl := &a.mine[i]
		if pl.Fixed {
			lists = append([]*music.Playlist{pl}, lists...)
			names = append([]string{"我喜欢的音乐"}, names...)
		} else {
			lists = append(lists, pl)
			names = append(names, pl.Name)
		}
	}
	return lists, names
}

// queueAddDrawer is the listener's playlists, under the queue's head while
// they add one to the queue: the liked songs first, then the others; the
// one chosen goes onto the end of the queue, and the drawer closes.
func (a *app) queueAddDrawer(look queueLook) {
	panicStub()
}

// queuePlaylist puts the playlist id's songs onto the end of the queue,
// loading the playlist first if it has not been.
func (a *app) queuePlaylist(ref music.Ref) {
	if pl := a.playlists[ref]; pl != nil && len(pl.Tracks) > 0 {
		a.addAllToQueue(pl.Tracks)
		return
	}
	a.toast = "正在载入歌单…"
	gen := a.accountGen
	go func() {
		pl, err := sourcePlaylist(ref)
		a.post(func() {
			if gen != a.accountGen {
				return
			}
			if err != nil || pl == nil {
				a.toast = "歌单载入失败，请稍后再试"
				return
			}
			a.addAllToQueue(pl.Tracks)
		})
	}()
}

// queueGhost draws the row of tr, a song just taken out of the queue, as
// it was as it was taken out: under the pointer, its ✕ showing.
func (a *app) queueGhost(tr *music.Track, look queueLook, rowH, coverSize float32) {
	panicStub()
}

// takeOutOfQueue takes the songs asked to be out of the queue, as its rows
// are built, each row leaving where it was (list_leave.go).
func (a *app) takeOutOfQueue(now time.Time, rowH float32, look queueLook, coverSize float32) {
	pl := a.pl
	for _, gone := range a.queueTakeOut {
		order, _ := pl.PlayOrder()
		q := pl.Queue()
		at := slices.IndexFunc(order, func(i int) bool { return q[i].Key() == gone.Key() })
		if at < 0 || !pl.RemoveAt(at) {
			continue
		}
		a.rowsLeave("queue", now, rowGone{index: at, h: rowH, key: gone.Key(), draw: func() {
			a.queueGhost(&gone, look, rowH, coverSize)
		}})
	}
	a.queueTakeOut = a.queueTakeOut[:0]
}

// settleQueueTakeOut takes out, at the end of a frame that built no queue
// rows, the songs still asked to go: the pane that asked closed, or went
// at once with motion off, and no row is left to leave from.
func (a *app) settleQueueTakeOut() {
	built := a.queueRowsBuilt
	a.queueRowsBuilt = false
	if built || len(a.queueTakeOut) == 0 {
		return
	}
	pl := a.pl
	for _, gone := range a.queueTakeOut {
		order, _ := pl.PlayOrder()
		q := pl.Queue()
		if at := slices.IndexFunc(order, func(i int) bool { return q[i].Key() == gone.Key() }); at >= 0 {
			pl.RemoveAt(at)
		}
	}
	a.queueTakeOut = a.queueTakeOut[:0]
}
