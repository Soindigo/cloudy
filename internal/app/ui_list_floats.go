package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// listFloatAway is how many rows a list is scrolled past before its button
// back to the top shows.
const listFloatAway = 12

// listFloats are the two small round buttons at the lower right of a list
// of songs, over the rows: back to the top, once scrolled well away from
// it, and under it, to the song playing, when it is in the list and out of
// view. Long playlists and the daily songs had no way back but scrolling
// (viewers, 1.3.1).
func (a *app) listFloats(bottom float32, grid bool) {
	panicStub()
}

// listGlide is how the list glides to the top or to the song playing.
var listGlide = ui.Animation{Duration: 520 * time.Millisecond, Ease: ui.EaseInOut}
