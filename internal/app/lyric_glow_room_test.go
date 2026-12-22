package app

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
)

// The glow round a line set large reaches past the line's padding: the
// lyrics pane clipped it at its left and top, a hard edge in the light
// (#596). With the room the pane keeps, it fades out smoothly across where
// the pane's lines begin, and the lines are where they were.
func TestLyricGlowNotCutByThePane(t *testing.T) {
	line := lyrics.Line{At: 0, End: 9 * time.Second, Text: "わたしは", Timed: true}
	for k, r := range []rune(line.Text) {
		s := time.Duration(k) * time.Second
		line.Words = append(line.Words, lyrics.Word{Text: string(r), Start: s, End: s + time.Second})
	}
	frame := func(room bool) (*image.RGBA, ui.Rect) {
		a := &app{settings: settings{GlowLevel: 1}, glowColor: white, sweepPosFixed: 2500 * time.Millisecond}
		st := linesStyle{size: 75, weight: 800, lineHeight: 1.25}
		var at ui.Rect
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.Root().Style(style.Background(style.RGB(20, 24, 60)))
			ui.Column().Style(style.Position(style.Absolute), style.Left(100), style.Top(60), style.Width(500), style.Height(250)).Children(func() {
				scroll := ui.ScrollView().Key("lyrics").Style(style.Grow(1))
				if room {
					keepGlowRoom(scroll, &st, 0)
				}
				scroll.Children(func() {
					row := ui.ButtonBase().Key("line").Style(style.Direction(style.Vertical), style.Align(style.Start), style.Padding(10, 12))
					at = row.LayoutBounds()
					row.Children(func() {
						ui.Box().Style(style.Width(320), style.Height(94)).Children(func() { a.lineGlow(line, st) })
					})
				})
			})
		}, 700, 360)
		tt.Frame()
		tt.Frame()
		return tt.Image(), at
	}
	img, at := frame(true)
	if _, was := frame(false); at.X != was.X || at.Y != was.Y {
		t.Fatalf("the room moved the line from %+v to %+v", was, at)
	}
	step := func(a, b image.Point) int {
		return absInt(int(img.RGBAAt(a.X, a.Y).R) - int(img.RGBAAt(b.X, b.Y).R))
	}
	// Across the line's left edge, where the pane began, and its top.
	x, y := int(at.X), int(at.Y+at.H/2)
	// TODO(mygo 1.0): step reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
	if s := step(image.Pt(x, y)); s > 2 {
		t.Errorf("the glow steps by %d across the pane's left edge", s)
	}
	x, y = int(at.X+60), int(at.Y)
	// TODO(mygo 1.0): step reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
	if s := step(image.Pt(x, y)); s > 2 {
		t.Errorf("the glow steps by %d across the pane's top", s)
	}
}
