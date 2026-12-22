package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The comments of Now Playing have no tab of their own: the comments
// button by the heart brings them out from the right in a drawer of
// glass, over the pane, which keeps its width and its lines where they
// were (the user, 2026-12-08: the drawer took the lyrics' room, and they
// moved to the middle); the button again, or the cross on the drawer,
// puts them away.

// npDrawerW is how wide the drawer is, at most.
const npDrawerW = 404

// npDrawerMove is how the drawer comes out and goes back.
var npDrawerMove = ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: 0.06}}

// npDrawerWidth is how wide the drawer is in a view w wide.
func npDrawerWidth(w float32) float32 {
	return min(npDrawerW, max(300, w*0.36))
}

// commentDrawer is the drawer of tr's comments, as far out as a.npDrawer
// says, in a view w wide.
func (a *app) commentDrawer(tr func() *music.Track, w func() float32) {
	ui.Show(now(func() bool { return a.npDrawer.Get() > 0.001 }), func() {
		a.drawComments(commentDrawerLook{
			key: "comment-drawer", k: a.npDrawer.Get, opacity: just(float32(1)), out: now(a.npCommentsOut),
			w: func() float32 { return npDrawerWidth(w()) }, top: topBar() + 4, bottom: just(float32(16)),
			// The count rolls as it changes, from one song's to the next, and
			// holds the last song's while the next one's loads.
			cs: a.commentsFor(tr()), count: now(a.commentCount), close: func() { a.npComments = false },
		})
	})
}

// commentDrawerLook is where a drawer of comments is, and whose they are.
type commentDrawerLook struct {
	key        string
	k, opacity func() float32 // how far out it is, and how opaque the view is it is over
	out        func() bool
	still      bool // it fades where it is rather than come from the side
	w          func() float32
	top        float32
	bottom     func() float32
	cs         *commentState
	count      func() int
	about      func() string // whose comments they are, under the title: a song's
	close      func()
}

// drawComments is a drawer of comments at the right of a view.
func (a *app) drawComments(l commentDrawerLook) {
	panicStub()
}

// cmInk is the ink of the comments, on the drawer: a pane that takes the
// theme, dark ink in a light one (the user, 1.3.7-test.6: it stayed dark).
func (a *app) cmInk() s.Color { return a.inkOn(false).text }

// cmShimmer is the skeleton of comments loading, in the drawer's ink.
func (a *app) cmShimmer() shimmer {
	ink := a.cmInk()
	return shimmer{base: ink.Alpha(0.1), sheen: ink.Alpha(0.2)}.in()
}

// npCommentsHere reports whether the pane Now Playing shows is where the
// comments' drawer comes out: the lyrics, or an episode's words in their
// place. Over the other panes it stays away, and comes back with the
// lyrics (the owner, 2026-12-01: it stayed out over them).
func (a *app) npCommentsHere() bool {
	switch a.npPane {
	case paneLyrics, paneProgram, paneCaptions:
		return true
	}
	return false
}

// npCommentsOut reports whether the drawer is out.
func (a *app) npCommentsOut() bool { return a.npComments && a.npCommentsHere() }

// openNpComments brings the drawer out, over the lyrics: from another
// pane, the lyrics come first (an episode's words, for an episode), the
// pane the listener keeps choosing left as it is.
func (a *app) openNpComments() {
	a.npComments = true
	if !a.npCommentsHere() {
		a.npPane = paneLyrics
	}
}
