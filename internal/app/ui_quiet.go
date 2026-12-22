package app

import (
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
	"github.com/nya-owo/cloudy/internal/music"
)

// Through the quiet parts of a song, its intro, an interlude or its outro,
// the lyrics dim, and one of its hot comments (热评) rises in where they
// were, down the lyrics pane or in the middle of the stage, with who wrote
// it and how many liked it, giving way as the singing comes back. A long quiet shows a few, one after another; a song without
// lyrics shows them all along, and so does every song in 热评模式 all
// along (settings.HotAll), as NetEase’s 心动乐评 does. A click on one opens
// the comments. The listener turns them on (settings.HotComments).

const (
	quietLeast = 8 * time.Second         // the shortest quiet a comment shows in
	quietLead  = 1200 * time.Millisecond // into the quiet before it shows
	quietTail  = 1000 * time.Millisecond // before the singing, it is gone
	quietSlot  = 10 * time.Second        // about how long each shows in a long quiet
	quietRunes = 140                     // the longest comment shown
)

// quietState is the quiet parts of the song Now Playing shows, and the
// comment shown in one, kept as it fades away.
type quietState struct {
	track  music.TrackKey
	lines  int  // how many lines they were found among
	all    bool // the whole song is one quiet (settings.HotAll)
	quiets []lyrics.Quiet
	cm     *music.Comment
}

// quietComment returns the hot comment to show at pos, nil for none, and
// how long until that changes, 0 for never.
func (a *app) quietComment(tr *music.Track, lines []lyrics.Line, loaded bool, pos time.Duration) (*music.Comment, time.Duration) {
	if !a.settings.HotComments {
		return nil, 0
	}
	qs := &a.quiet
	all := a.settings.HotAll
	if qs.track != tr.Key() || qs.lines != len(lines) || qs.all != all || qs.quiets == nil {
		qs.track, qs.lines, qs.all = tr.Key(), len(lines), all
		qs.quiets = lyrics.Quiets(lines, tr.Length(), quietLeast)
		if (all || len(lines) == 0 && loaded) && tr.Length() >= quietLeast {
			qs.quiets = []lyrics.Quiet{{From: 0, To: tr.Length()}}
		}
		if qs.quiets == nil {
			qs.quiets = []lyrics.Quiet{}
		}
	}
	var hot []*music.Comment
	if cs := &a.comments; cs.track == tr.Key() {
		for i := range cs.hot {
			if n := utf8.RuneCountInString(cs.hot[i].Text); n > 0 && n <= quietRunes {
				hot = append(hot, &cs.hot[i])
			}
		}
	}
	if len(hot) == 0 {
		return nil, 0
	}
	shown := 0 // the comments the quiets before showed
	for _, q := range qs.quiets {
		from, to := q.From+quietLead, q.To-quietTail
		if pos < from {
			return nil, from - pos
		}
		// As many as fit about a slot each, sharing the quiet evenly.
		slots := max(1, int((to-from+quietSlot/2)/quietSlot))
		each := (to - from) / time.Duration(slots)
		if pos < to {
			slot := min(int((pos-from)/each), slots-1)
			next := to
			if slot+1 < slots {
				next = from + time.Duration(slot+1)*each
			}
			return hot[(shown+slot)%len(hot)], next - pos
		}
		shown += slots
	}
	return nil, 0
}

// quietShown returns how far a hot comment has come in on el, the
// lyrics, from 0 to 1, keeping it to show as it goes, and whether one
// shows now.
func (a *app) quietShown(el ui.Element, tr *music.Track, lines []lyrics.Line, loaded bool) (float32, bool) {
	panicStub()
	var r0 float32
	var r1 bool
	return r0, r1
}

// quietFaded is how much of the lyrics shows under a hot comment.
const quietFaded = 0.06

// quietUnder fades e, the lyrics, under a hot comment as far in as dim,
// and hides it once the comment is all in.
func quietUnder(e ui.Element, dim float32) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// quietCard shows the hot comment kept, top down the pane, as far in as
// dim.
func (a *app) quietCard(dim, top float32) {
	panicStub()
}

// stageQuiet shows the hot comment kept in the middle of the stage, w
// wide, its lines sung at f, as far in as dim.
func (a *app) stageQuiet(dim, f, w float32) {
	panicStub()
}

// hotCard shows the hot comment kept, its words at size, as far in as dim;
// place puts it where it goes.
func (a *app) hotCard(dim, size float32, place func(ui.Element)) {
	panicStub()
}
