package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Now Playing grows calm while it is left alone: the pointer still for
// npCalmStill, or out of the window for npCalmAway. The controls fade away,
// but the play button, and those of them that take room in the cover's
// column fold up, so the cover grows into it; the pointer moving, or a
// touch, brings them back. Nothing calms while something is held or open.

const (
	npCalmStill = 3 * time.Second
	npCalmAway  = 1200 * time.Millisecond
)

// npCalmState follows the pointer over Now Playing.
type npCalmState struct {
	at    mygo.Point // the pointer on the screen
	size  ui.Point   // of the window, as last built
	woke  bool       // pressed, scrolled or typed on while calm
	in    bool
	calm  bool      // calm, or growing so
	moved time.Time // the pointer last moved, came in or went out
	// folded is how tall each piece that folds up was, open.
	folded map[string]float32
	// infoH is how tall what plays (title and artist) came out, and
	// under how tall what goes under it, last laid out awake.
	infoH, under float32
	// cardA and cardC are whether the cover went beside the title last,
	// awake and calm.
	cardA, cardC bool
}

// foldedTotal is how much room the pieces that fold up take, open.
func (st *npCalmState) foldedTotal() float32 {
	var sum float32
	for _, h := range st.folded {
		sum += h
	}
	return sum
}

// npCalmness is how calm Now Playing is, 0 to 1, animated, for root, the
// view: it hides the pointer while calm over it.
func (a *app) npCalmness(root ui.Element, pointerIn bool) float32 {
	panicStub()
	var r0 float32
	return r0
}

// npCalmEase starts and ends gently; npWakeEase starts sooner, for the
// controls to answer the pointer, but not with the jump of motionEase,
// whose first frames did most of the way (the layout, which follows only
// part of the curve, went in a tenth of a second).
var (
	npCalmEase = ui.CubicBezier(0.45, 0, 0.2, 1)
	npWakeEase = ui.CubicBezier(0.3, 0, 0.15, 1)
)

// npCalmFade is how far the controls have faded at calmness k: they are
// gone by its middle, before anything moves much.
// The calmness is eased already: these take their part of it as it is,
// for a second ease on top would hurry its middle.
func npCalmFade(k float32) float32 { return clamp01(k / 0.5) }

// npCalmLay is how far the layout has gone to its calm one at calmness k:
// it starts once the controls are mostly faded, so nothing moves while it
// can still be read.
func npCalmLay(k float32) float32 { return clamp01((k - 0.2) / 0.8) }

// npCalmCover lies over a calm Now Playing, under its top strip (which
// drags the window), with no pointer: the pointer over a button or a line
// of lyrics took theirs, a hand, and stayed. The first press, wheel or key
// on it wakes the view, and does nothing else: what was under it is
// faded and may not be where it looks.
func (a *app) npCalmCover() {
	panicStub()
}

// npBusy reports whether something in Now Playing is in use: a menu, a
// dialog or a popover open, or the progress held.
func (a *app) npBusy() bool {
	return a.menu.open || a.npScrub.held || a.npScrub.active || a.more.queue.open || a.npCommentsOut()
}

// npFade fades e as Now Playing calms, and lets the pointer through it once
// mostly gone: a first touch then wakes the view rather than pressing what
// was there.
func npFade(e ui.Element, calm float32) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// npFold is a piece of the cover's column that folds up as Now Playing
// calms, fading as it goes: as tall as body is, open, and none at all once
// calm.
func (a *app) npFold(key string, calm float32, body func()) {
	panicStub()
}

// npCursor is where the pointer is on the screen; tests, with no app
// running to ask, replace it.
var npCursor = func() mygo.Point { return mygo.Screen.CursorScreenPoint() }
