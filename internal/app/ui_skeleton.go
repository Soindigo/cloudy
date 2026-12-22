package app

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skeletons stand in for what is loading: gray blocks in its shape, which
// it takes the place of without moving anything, and over them a lighter
// band sweeping, across all the blocks of a view in step.

// shimmer is how the blocks of a skeleton look.
type shimmer struct {
	base, sheen style.Color
	span        float32 // the width the band crosses: the window's
	still       bool    // the desktop asks for less motion: no band
}

const (
	shimmerPeriod = 1600 * time.Millisecond
	shimmerSweep  = 1100 * time.Millisecond // of the period, the band crossing; then it rests
	shimmerBand   = 260                     // DIPs
)

// pageShimmer is the shimmer of the pages, on their background.
func (a *app) pageShimmer() shimmer {
	a.sawSkeleton()
	s := shimmer{base: style.RGBA(0, 0, 0, 0.06), sheen: style.RGBA(0, 0, 0, 0.022)}
	if a.pal.dark {
		s.base, s.sheen = white.Alpha(0.07), white.Alpha(0.13)
	}
	return s.in()
}

// npShimmer is the shimmer over the now playing view's backdrop.
func npShimmer() shimmer {
	return shimmer{base: white.Alpha(0.1), sheen: white.Alpha(0.2)}.in()
}

func (s shimmer) in() shimmer {
	panicStub()
	var r0 shimmer
	return r0
}

// paint fills r, its corners rounded by radius, as a block of the skeleton.
func (s shimmer) paint(p *ui.Painter, r ui.Rect, radius float32) {
	if s.still || r.W <= 0 {
		p.Fill(r, s.base, radius)
		return
	}
	at := time.Duration(p.Now().UnixNano() % int64(shimmerPeriod))
	if at >= shimmerSweep {
		p.Fill(r, s.base, radius)
		p.RepaintAfter(shimmerPeriod - at)
		return
	}
	p.AnimationFrameRate(60)
	t := float32(at) / float32(shimmerSweep)
	x := -shimmerBand/2 + t*(s.span+shimmerBand)
	if x+shimmerBand/2 < r.X || x-shimmerBand/2 > r.X+r.W {
		p.Fill(r, s.base, radius)
		return
	}
	// The band's place along the block, which it may lie partly beyond.
	along := func(x float32) float32 { return (x - r.X) / r.W }
	p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
		{Color: s.base, At: along(x - shimmerBand/2)},
		{Color: s.sheen, At: along(x)},
		{Color: s.base, At: along(x + shimmerBand/2)},
	}}, radius)
}

// bone is a block of the skeleton, as big as it is laid out.
func (s shimmer) bone(radius float32) ui.Element {
	return ui.Box().Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { s.paint(p, r, radius) })
}

// text is a line of text at size, as tall as the line and as wide as it
// is laid out, its block the height of the letters.
func (s shimmer) text(size, lineHeight float32) ui.Element {
	return ui.Box().Style(style.NoShrink(true), style.Height(size*lineHeight)).Draw(func(p *ui.Painter, r ui.Rect) {
		h := size * 0.78
		s.paint(p, ui.Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: r.W, H: h}, h*0.32)
	})
}

// boneWidths vary the lines of a skeleton, as the lengths of what they
// stand for do, as percentages.
var boneWidths = [...]float32{62, 44, 78, 53, 70, 38, 66, 49, 82, 57, 41, 73}

func boneWidth(i int) float32 { return boneWidths[i%len(boneWidths)] }

// Skeletons of the pages, shaped as homePage, chartsPage, trackRows and
// the cards they show.

func (a *app) homeSkeleton(s shimmer) {
	// TODO(mygo 1.0): bone no longer takes a context: give the key to the element it makes with .Key
	s.bone(dailyRadius).Style(style.Height(dailyHeight), style.Margin(0, 0, deckPeek+deckBoard, 0))
	cards := a.columns(168)
	// In the order of the page to come, those it hides left out (#228).
	for _, id := range a.settings.homeOrder() {
		if !a.settings.homeOn(id) {
			continue
		}
		switch id {
		case "daily":
			if a.profile != nil {
				a.section("今日为你推荐")
				// TODO(mygo 1.0): playlistCardsSkeleton no longer takes a context: give the key to the element it makes with .Key
				a.playlistCardsSkeleton(s, cards, 168, false)
			}
		case "charts":
			a.section("官方榜单")
			a.chartCardsSkeleton(s)
		case "playlists":
			a.recommendedPlaylists()
		}
	}
}

func (a *app) chartCardsSkeleton(s shimmer) {
	cols := min(4, max(2, a.columns(260)))
	// TODO(mygo 1.0): .Columns(cols) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.Gap(20)).Children(func() {
		for i := range 4 {
			// TODO(mygo 1.0): .Background(a.pal.hover) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key(i).Style(style.Gap(14), style.Padding(12), style.Radius(14), style.Align(style.Center), style.Background(a.pal.hover)).Children(func() {
				s.bone(8).Style(style.Width(84), style.Height(84))
				ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(5)).Children(func() {
					s.text(14, 1.3).Style(style.Width(style.Percent(46)))
					for j := range 3 {
						// TODO(mygo 1.0): .WidthPercent(boneWidth(i*3 + j)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						s.text(12, 1.3).Style(style.Width(style.Percent(boneWidth(i*3 + j))))
					}
				})
			})
		}
	})
}

// playlistCardsSkeleton is n of playlistCard's cards, in columns at least
// min DIPs wide, with a line for how often they update if freq.
func (a *app) playlistCardsSkeleton(s shimmer, n int, min float32, freq bool) {
	// TODO(mygo 1.0): .Columns(a.columns(min)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Columns(style.Repeat(a.columns(min), style.Fr(1))), style.GapX(20), style.GapY(28)).Children(func() {
		for i := range n {
			ui.Column().Key(i).Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
				s.bone(14).Style(style.AspectRatio(1))
				ui.Column().Style(style.Gap(0)).Children(func() {
					s.text(13, 1.35).Style(style.Width(style.Percent(92)))
					// TODO(mygo 1.0): .WidthPercent(boneWidth(i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					s.text(13, 1.35).Style(style.Width(style.Percent(boneWidth(i))))
				})
				if freq {
					s.text(12, 1.3).Style(style.Width(style.Percent(40)), style.Margin(-6, 0, 0, 0))
				}
			})
		}
	})
}

// trackSkeleton is trackRows while its tracks load: rows of blocks under
// the header, which may hold blocks of its own.
func (a *app) trackSkeleton(s shimmer, covers bool, header func()) {
	panicStub()
}

// playlistHeaderSkeleton is playlistHeader while the playlist loads.
func (a *app) playlistHeaderSkeleton(s shimmer) {
	panicStub()
}

// Skeletons of the now playing view.

// commentSkeleton is n of commentRow's comments.
func commentSkeleton(s shimmer, n int) {
	for i := range n {
		ui.Row().Key(i).Style(style.Padding(12), style.Gap(12), style.Align(style.Start)).Children(func() {
			s.bone(17).Style(style.Width(34), style.Height(34))
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6)).Children(func() {
				// TODO(mygo 1.0): .Width(60 + boneWidth(i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				s.text(13, 1.3).Style(style.Width(60 + boneWidth(i)))
				ui.Column().Children(func() {
					s.text(15, 1.55).Style(style.Width(style.Percent(94)))
					if i%3 != 2 {
						// TODO(mygo 1.0): .WidthPercent(boneWidth(i + 2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						s.text(15, 1.55).Style(style.Width(style.Percent(boneWidth(i + 2))))
					}
				})
				s.text(11.5, 1.3).Style(style.Width(96))
			})
		})
	}
}

// lyricsSkeleton is lyricsPane's lines while they load.
func lyricsSkeleton(s shimmer) {
	ui.Column().Style(style.Gap(6), style.Padding(0, 8, 0, 0)).Children(func() {
		for i := range 7 {
			ui.Box().Key(i).Style(style.Padding(10, 12)).Children(func() {
				// TODO(mygo 1.0): .WidthPercent(boneWidth(i+1) * 0.9) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				s.text(30, 1.25).Style(style.Width(style.Percent(boneWidth(i+1) * 0.9)))
			})
		}
	})
}

// stageSkeleton is stageLine's words while the lyrics load.
func stageSkeleton(s shimmer, f, w float32) {
	panicStub()
}

// qrSkeleton fills a QR code's room with what looks like one, at its
// size, its quiet zone pad: three finders, and modules between them.
func qrSkeleton(s shimmer, pad float32) ui.Element {
	return ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		const n = 25
		cell := (min(r.W, r.H) - 2*pad) / n
		x0, y0 := r.X+(r.W-cell*n)/2, r.Y+(r.H-cell*n)/2
		at := func(x, y, w, h int) ui.Rect {
			return ui.Rect{X: x0 + float32(x)*cell, Y: y0 + float32(y)*cell, W: float32(w) * cell, H: float32(h) * cell}
		}
		finder := func(x, y int) bool { return (x < 8 || x >= n-8) && y < 8 || x < 8 && y >= n-8 }
		for _, f := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
			x, y := f[0], f[1]
			for _, e := range []ui.Rect{at(x, y, 7, 1), at(x, y+6, 7, 1), at(x, y+1, 1, 5), at(x+6, y+1, 1, 5)} {
				s.paint(p, e, 0)
			}
			s.paint(p, at(x+2, y+2, 3, 3), cell*0.4)
		}
		// Modules, a run of them at a time, in a fixed pattern.
		for y := range n {
			run := -1
			for x := 0; x <= n; x++ {
				h := uint32(x*73856093^y*19349663) * 2654435761
				on := x < n && !finder(x, y) && h>>29 < 4
				switch {
				case on && run < 0:
					run = x
				case !on && run >= 0:
					s.paint(p, at(run, y, x-run, 1), cell*0.3)
					run = -1
				}
			}
		}
	})
}
