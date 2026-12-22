package app

import (
	"bytes"
	_ "embed"
	"image"
	"log"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/cloudmark"
)

// Where the app's source is, as the AGPL asks of a modified version, and its
// first author's project: Cloudy was made from egoist/mygo-cloudmusic, since
// archived, which goes on as mygo-music.
const (
	appSource     = "https://github.com/nya-owo/cloudy"
	appOrigin     = "https://github.com/" + appOriginName
	appOriginName = "egoist/mygo-music"
)

func embeddedBitmap(b []byte) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		img, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			log.Printf("brand: %v", err)
			return nil
		}
		return ui.NewBitmap(img)
	})
}

// markView is the icon's C alone, in one colour: what shows where a page
// has nothing to show.
func markView(size float32, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillPath(markPath(cloudmark.Mark(), r.X+r.W/2, r.Y+r.H/2, r.W*.42), color)
	})
}

// nMark is markView for the new engine.
func nMark(size func() float32, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillPath(markPath(cloudmark.Mark(), r.X+r.W/2, r.Y+r.H/2, r.W*.42), color)
	})
}

// aboutLink is a link at the foot of 关于: its words and an arrow out.
func aboutLink(ink paneInk, label string) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// openLink opens a page in the browser, off the frame.
func openLink(url string) {
	go func() {
		if err := mygo.Shell.OpenExternal(url); err != nil {
			log.Printf("open %s: %v", url, err)
		}
	}()
}

// How the app comes in as it starts (1.3.2, the user's 方案 A): the app's
// icon and a glint crossing it; the C on it turning as its square fades,
// the cloud in it filling in (2026-12-09, with the C icon), a disc then that
// a record, the cat on its label, shows through as it rises; the record
// flying into the player bar's cover as the veil over the app lifts,
// landing with a ring. (Until 1.3.12 the icon was a record player, drawn
// here, its arm lifting; until 2026-12 a cat, the record rising out of it.)
// Times in ms from the start; all of it is painted by one element, by the
// time, so that the frames are painted only, however busy the first page
// is as it loads under it.
const (
	splashEnd   = 1180 * time.Millisecond
	splashTile  = 196 // the icon's side
	splashLiftR = 0.5 // the record's radius risen, of the tile
)

// splash is the start of the app (above), over the window. It takes no
// clicks, for nothing to wait on it.
func (a *app) splash() {
	panicStub()
}

// The icon, its name under it, stays a while before the record rises off
// it and flies into the bar: 2.5 s in all (1.3.10, the user's choice; the
// 1.18 s of before went by too fast to read it).
const (
	splashHoldAt = 200 * time.Millisecond // the icon in, its name shown
	splashHold   = splashTotal - splashEnd
	splashTotal  = 2500 * time.Millisecond
)

// splashTime is where in the start's course (drawSplash's t) it is, gone
// after it began: held at splashHoldAt for splashHold.
func splashTime(gone time.Duration) time.Duration {
	switch {
	case gone <= splashHoldAt:
		return gone
	case gone <= splashHoldAt+splashHold:
		return splashHoldAt
	}
	return gone - splashHold
}

// splashCenter is where the icon stands in the window r: its middle, a
// little up for the name under it.
func splashCenter(r ui.Rect) (x, y float32) {
	return r.X + r.W/2, r.Y + r.H/2 - 22
}

// drawSplash paints the start at t ms.
func (a *app) drawSplash(p *ui.Painter, r ui.Rect, t float32, bg s.Color, dark bool) {
	panicStub()
}

// splashTurn is how far, in degrees, the record has turned by t ms: still
// on the icon, spinning up as it rises, easing down to the bar's turn.
func splashTurn(t float32) float32 {
	speed := func(s float32) float32 { // turns a second
		up := 1 - (1-clamp01((s-300)/320))*(1-clamp01((s-300)/320))*(1-clamp01((s-300)/320))
		down := clamp01((s - 760) / 390)
		down = down * down * (3 - 2*down)
		return lerp(up*1.8, .35, down)
	}
	var a float32
	for s := float32(0); s < t; s += 4 {
		a += speed(s) * 4 / 1000 * 360
	}
	return a
}

// splashLook is the icon the start shows: the release's, or the solid one
// the settings may choose; the listener's own picture has no C to close,
// so its start is the release's.
func splashLook(look string, dark bool) cloudmark.Look {
	switch {
	case look == "solid" && dark:
		return cloudmark.SolidDark
	case look == "solid":
		return cloudmark.Solid
	case dark:
		return cloudmark.GradientDark
	}
	return cloudmark.Gradient
}

// splashGradient is a look's colours as the icon has them, from the top
// left down to the bottom, at alpha.
func splashGradient(stops []string, alpha float32) ui.LinearGradient {
	if len(stops) == 1 {
		stops = []string{stops[0], stops[0]}
	}
	g := ui.LinearGradient{Angle: 151}
	for i, h := range stops {
		g.Stops = append(g.Stops, ui.GradientStop{Color: s.Hex(h).Alpha(alpha), At: float32(i) / float32(len(stops)-1)})
	}
	return g
}

// splashTint is a look's colour at its start (0) or end (1).
func splashTint(stops []string, at int) s.Color {
	return s.Hex(stops[min(at, len(stops)-1)])
}

// splashLabel is the start's record label: the icon's C, turning, on
// the colours of its mark.
func splashLabel(p *ui.Painter, disc ui.Rect, look cloudmark.Look, angle float32) {
	cx, cy := disc.X+disc.W/2, disc.Y+disc.H/2
	lr := disc.W * .18
	label := ui.Rect{X: cx - lr, Y: cy - lr, W: 2 * lr, H: 2 * lr}
	p.FillGradient(label, splashGradient(look.Mark, 1), lr)
	p.Transform(ui.Rotation(angle).Around(cx, cy), func() {
		p.FillPathGradient(markPath(cloudmark.Mark(), cx, cy, lr*.62), splashGradient(look.Tile, 1))
	})
	p.Border(label, s.RGBA(0, 0, 0, 0.35), 1.5, lr)
}

// markPath is an outline of the icon's grid, its disc at (x, y) of r.
func markPath(o cloudmark.Outline, x, y, r float32) *ui.Path {
	k := float64(r) / cloudmark.R
	pt := func(q cloudmark.Pt) (float32, float32) {
		return x + float32((q.X-cloudmark.CX)*k), y + float32((q.Y-cloudmark.CY)*k)
	}
	path := &ui.Path{}
	path.MoveTo(pt(o.Start))
	for _, sg := range o.Segs {
		ex, ey := pt(sg.P[2])
		if sg.Line {
			path.LineTo(ex, ey)
			continue
		}
		ax, ay := pt(sg.P[0])
		bx, by := pt(sg.P[1])
		path.CubeTo(ax, ay, bx, by, ex, ey)
	}
	return path.Close()
}
