package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The wall lays the queue out as a wall of its covers, under the song
// playing: dragged, it moves every way and, thrown, glides on; swiped
// across the trackpad, it follows the fingers; a click on a cover plays
// it. Where the wall meets the song above, its covers fade into a frost
// as they go under it.

// The wall's covers, the gaps between them, and how far one is from the
// next.
const (
	wallTile  = 112
	wallGap   = 14
	wallPitch = wallTile + wallGap
)

// wallGlide is how the wall glides on once thrown, and to the song
// playing.
var wallGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 800 * time.Millisecond}}

// wallState is the wall as the pointer and the trackpad move it.
type wallState struct {
	off   ui.Point // where Draggable rests it
	pan   ui.Point // where the trackpad moved it, besides
	shown ui.Point // where Draggable showed it in the last frame
	// The song the wall last brought into view, none until it shows.
	track music.TrackKey
	find  wallFind
}

// wallLayout is how the wall lays out its covers in an area: as many
// columns as rows, and the offsets it rests at, within bounds.
type wallLayout struct {
	cols, rows int
	bounds     ui.Rect
}

// layWall lays n covers out in an area w×h, keeping the first row top
// down from the area's top, out of the frost, and the last foot up from
// its foot, above the controls. A long queue makes a wall wider than tall,
// and wider than the area, which the pointer then moves along both axes;
// a short one is centered, as wide as it needs.
func layWall(n int, w, h, top, foot float32) wallLayout {
	const pad = 48
	fit := max(1, int((w-2*pad+wallGap)/wallPitch))
	cols := max(min(n, fit), int(math.Ceil(math.Sqrt(float64(n)*2.5))))
	cols = max(1, min(cols, n))
	rows := (n + cols - 1) / cols
	cw, ch := float32(cols)*wallPitch-wallGap, float32(rows)*wallPitch-wallGap
	b := ui.Rect{X: w - pad - cw, W: cw + 2*pad - w, Y: h - foot - ch, H: ch + top + foot - h}
	if b.W < 0 {
		b.X, b.W = (w-cw)/2, 0
	}
	if b.H < 0 {
		b.Y, b.H = top, 0
	}
	return wallLayout{cols, rows, b}
}

// clamp returns p held within the offsets the wall rests at.
func (l wallLayout) clamp(p ui.Point) ui.Point {
	b := l.bounds
	return ui.Point{X: max(b.X, min(p.X, b.X+b.W)), Y: max(b.Y, min(p.Y, b.Y+b.H))}
}

// cell returns where the cover of the i-th song is on the wall.
func (l wallLayout) cell(i int) ui.Point {
	return ui.Point{X: float32(i%l.cols) * wallPitch, Y: float32(i/l.cols) * wallPitch}
}

// centre returns the offset that brings the i-th song's cover to the
// middle of the area w×h between top and foot, as near as the wall goes.
func (l wallLayout) centre(i int, w, h, top, foot float32) ui.Point {
	at := l.cell(i)
	return l.clamp(ui.Point{X: w/2 - at.X - wallTile/2, Y: (top+h-foot)/2 - at.Y - wallTile/2})
}

// shows reports whether the i-th song's cover is wholly in the area w×h
// between top and foot, with the wall at off.
func (l wallLayout) shows(i int, off ui.Point, w, h, top, foot float32) bool {
	at := l.cell(i)
	x, y := off.X+at.X, off.Y+at.Y
	return x >= 0 && x+wallTile <= w && y >= top && y+wallTile <= h-foot
}

// wallPane fills Now Playing with the wall, the song playing over it and
// the controls along its foot.
func (a *app) wallPane(tr *music.Track, art *artwork, accent s.Color, w, h float32, pointerIn bool) {
	// The song starts under the tabs, which are over its left.
	top := topBar() + npTabsHeight
	songH := min(max(h*0.36, 200), 320)
	// The wall goes on under the foot of the song, into the frost; at
	// rest, its first row is clear of the frost and its last of the
	// controls' blur, which only covers going by pass under.
	const frost, foot = 72, 112
	wallY := top + songH - frost/2
	a.wall(wallY, w, h-wallY, frost, foot, frost)
	// Up into the frost, covers blur more and more and fade into the
	// backdrop, painted again over them, opaque by the frost's top: there
	// it shows what shows above it, so that no edge does.
	// TODO(mygo 1.0): .Top(wallY) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Key("wall-frost").Style(s.Position(s.Absolute), s.Top(wallY), s.Left(0), s.Right(0), s.Height(frost)).PassThrough(true).
		Material(glass.Blur{Radius: 16, Mask: &ui.LinearGradient{From: s.RGB(0, 0, 0), To: s.Transparent, Angle: 180}}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			a.backdropOver(p, ui.Rect{W: w, H: h}, r, func(t float32) float32 {
				return 1 - smoothstep(0.1, 0.85, t)
			})
		})
	// Down under the controls, they blur and fade most of the way, for
	// the controls to read over them.
	ui.Box().Key("wall-foot").Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(foot)).PassThrough(true).
		Material(glass.Blur{Radius: 14, Mask: &ui.LinearGradient{From: s.RGB(0, 0, 0), To: s.Transparent, Angle: 0}}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			a.backdropOver(p, ui.Rect{W: w, H: h}, r, func(t float32) float32 { return 0.7 * smoothstep(0, 0.9, t) })
		})
	a.wallSong(tr, art, top, songH)
	a.wallBar(accent)
	tabs := npTabsRow(w)
	// Searching, they show with the pointer out of the window too.
	reveal(tabs, just(pointerIn || a.wallState.find.open)).Children(func() {
		a.paneTabs(tabs)
		a.wallFindField()
	})
}

// wallSong is the song playing, over the wall: its cover, which breathes
// as Now Playing's does, its name, and the line of its lyrics sung, with
// the next.
func (a *app) wallSong(tr *music.Track, art *artwork, top, h float32) {
	panicStub()
}

// wall lays the queue's covers out in an area from y down to the
// window's foot, w×h, its first row top down from the area's top and its
// last foot above its foot, frost the height of the frost over its top.
func (a *app) wall(y, w, h, top, foot, frost float32) {
	panicStub()
}

// wallRow keys a row of the wall.
type wallRow int

// How far the rows sway across, either way, and how long one takes to
// sway from one side to the other.
const (
	wallSway     = 36
	wallSwayHalf = 7 * time.Second
)

// rowSwayTarget returns the side row r sways to at now, rows next to each
// other going opposite ways, and when it turns for the other.
func rowSwayTarget(r int, now time.Time) (float32, time.Duration) {
	half := int64(wallSwayHalf)
	k := now.UnixNano() / half
	to := float32(wallSway)
	if (k+int64(r))%2 != 0 {
		to = -to
	}
	return to, time.Duration(half - now.UnixNano()%half)
}

// wallLook is how a cover of the wall shows: the song playing ringed, the
// one under the pointer saying what it is, and searched, those that match
// glowing, the one the wall is at the most, and the others dim.
type wallLook struct {
	playing, caption bool
	match, at, dim   bool
	lift             float32
}

// wallTile is the cover of the i-th song of the queue, tr, x along its row.
func (a *app) wallTile(tr *music.Track, i int, x float32, look wallLook) {
	panicStub()
}

// wallBar is the controls along the foot of the wall: where the song is,
// and the transport between how far it has gone and how far it has left.
func (a *app) wallBar(accent s.Color) {
	pl := a.pl
	ui.Column().Key("wall-bar").Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Padding(0, 48, 24, 48), s.Gap(10)).Children(func() {
		// TODO(mygo 1.0): scrubber no longer takes a context: give the key to the element it makes with .Key
		a.scrubber(&a.npScrub, just(white.Alpha(0.18)), just(white.Alpha(0.9)), just(accent.Mix(white, 0.35)), 14)
		ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				ui.Text(clock(pl.Position())).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(white.Alpha(0.5)))
			})
			a.transport(just(white), just(white.Alpha(0.45)), just(white), 22)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Justify(s.End)).Children(func() {
				ui.Text("-"+clock(pl.Duration()-pl.Position())).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(white.Alpha(0.5)))
			})
		})
	})
}

func addPoint(p, q ui.Point) ui.Point { return ui.Point{X: p.X + q.X, Y: p.Y + q.Y} }

func subPoint(p, q ui.Point) ui.Point { return ui.Point{X: p.X - q.X, Y: p.Y - q.Y} }

// smoothstep goes from 0 at a to 1 at b, easing in and out.
func smoothstep(a, b, t float32) float32 {
	t = clamp01((t - a) / (b - a))
	return t * t * (3 - 2*t)
}
