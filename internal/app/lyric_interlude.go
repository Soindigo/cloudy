package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
)

// Through a long break in the singing, its intro or an interlude, the Now
// Playing lyrics hold three dots where the next line will come, lighting
// one after another and full as it begins, when they close up and give it
// their place (#428). The stage has its own (interlude): the breaks are the
// same.

const (
	interludeLeast  = 4 * time.Second // the shortest break the dots show in
	interludeAfter  = time.Second     // after the line before ends, they come
	interludeGap    = 6               // the gap between the lines (timedLines)
	interludeBreath = 1300 * time.Millisecond
)

// interludeKey keys the dots among the lines, by the line they come before.
type interludeKey int

// lyricDots are the dots the lyrics hold, kept as they close up.
type lyricDots struct {
	shown    bool // built: showing, or closing up
	fresh    bool // first built this frame: they open from nothing
	next     int  // the line they come before
	from, to time.Duration
	// space is the room they took in the lines as built last, with the gap
	// after them: the line they give way to moves up by as much.
	space float32
}

// interludeAfterLine returns the break after line cur, -1 for before the
// first, as the line it comes before and when the dots show through it,
// or next -1 for no break long enough.
func interludeAfterLine(lines []lyrics.Line, cur int) (next int, from, to time.Duration) {
	if len(lines) == 0 {
		return -1, 0, 0
	}
	if cur < 0 {
		if lines[0].At >= interludeLeast {
			return 0, 0, lines[0].At
		}
		return -1, 0, 0
	}
	if cur+1 >= len(lines) {
		return -1, 0, 0
	}
	end := max(lines[cur].End, lines[cur].At)
	if to := lines[cur+1].At; to-end > interludeLeast {
		return cur + 1, end + interludeAfter, to
	}
	return -1, 0, 0
}

// interludeDot is how wide each dot is, by the lines' type.
func interludeDot(st linesStyle) float32 {
	return min(18, max(10, st.size*0.48))
}

// interludeHeight is the height the dots take among the lines, open.
func interludeHeight(st linesStyle) float32 {
	return interludeDot(st) + 28
}

// interludeLit is how far dot i is lit, 0 to 1, progress through the break.
func interludeLit(progress float32, i int) float32 {
	return clamp01(progress*3 - float32(i))
}

// interludeDots builds the dots before line d.next, open while on and
// closing up after, and returns them. view and lag place them as the
// lines are placed.
func (a *app) interludeDots(d *lyricDots, on bool, pos time.Duration, st linesStyle, view ui.Rect, lag float32) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}
