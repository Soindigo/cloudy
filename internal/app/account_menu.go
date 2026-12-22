package app

import (
	"github.com/egoist/mygo/ui"
)

// The account menu grows out of the account row at the foot of the sidebar,
// as a sheet of glass: the row's hover turns into the pane, which keeps its
// foot on the row and rises, a little wider, the rows of the menu showing
// as it uncovers them, clearing from a blur. The row stays where it was, the
// menu's last row. Put away, the rows fade first and the pane sinks back
// into the row.

const (
	accountPad   = 6     // the pane's padding round its rows, as a menu's
	accountWider = 16    // how far past the row the pane reaches, to the right
	accountGone  = 0.002 // a menu shown less than this is gone
	accountGuess = 166   // the menu's height before it has been laid out
)

var (
	// accountOpening rises with a little give at the top, as a sheet.
	accountOpening = growOpen
	accountClosing = growClose
	accountLite    = motionFade
)

// accountMenuK is how far the account menu has grown out of row: 0 put
// away, 1 open, a little over on the way.
func (a *app) accountMenuK(row ui.Element) float32 {
	panicStub()
	var r0 float32
	return r0
}

// accountFull is where the open account menu is, h tall, over row: its foot
// on the row's, the row inside it as its last row.
func accountFull(row ui.Rect, h float32) ui.Rect {
	return ui.Rect{X: row.X - accountPad, Y: row.Y + row.H + accountPad - h, W: row.W + 2*accountPad + accountWider, H: h}
}

// accountShape is the pane of the account menu k of the way from row to
// full, and its corner radius: the row's, then a menu's.
func accountShape(row, full ui.Rect, k float32) (ui.Rect, float32) {
	return lerpRect(row, full, k), lerp(8, 20, clamp01(k))
}

// accountShown is how much the menu's rows show at k: once the pane has
// grown some, opening; they go before it shrinks much, put away.
func accountShown(k float32, open bool) float32 {
	if open {
		return smoothstep(0.3, 0.85, k)
	}
	return smoothstep(0.5, 0.9, k)
}

// accountMenu builds the account menu over row while it shows, k of the
// way out of it.
func (a *app) accountMenu(row ui.Element, k float32) {
	panicStub()
}
