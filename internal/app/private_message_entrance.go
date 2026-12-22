package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): ui.Element is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// A new row can be constructed in overscan, outside the viewport.
// Start only after its committed geometry actually reaches the viewport.
type privateBubbleEntrance struct {
	handle ui.Element
	at     time.Time
	done   bool
}

var privateHistoryFollow = ui.Animation{Duration: 240 * time.Millisecond, Ease: motionEase}

const privateBubbleDuration = 380 * time.Millisecond

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
func (a *app) privateBubbleMotion(row ui.Element, in *privateBubbleEntrance, history *trackListAt) {
	panicStub()
}
