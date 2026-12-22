package app

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/player"
)

// scrubState is a progress bar's own: the value dragged, while it is, and
// the levels of the music its smoke follows.
type scrubState struct {
	v float64
	// chorusNamed is the chorus the pointer was last over, named as it
	// goes (#94).
	chorusNamed songChorus
	// flownChoruses is how many choruses the progress flying between the
	// player bar and Now Playing drew last, for the tests.
	flownChoruses int
	// held is set while the pointer pressed on the bar is down, wherever
	// it has gone since: Pressed is false off the bar, which is thin.
	held   bool
	active bool // dragged since the last frame, to seek once let go
	// lens makes the knob a lens of glass, as the sliders of iOS 26 have,
	// for a bar on glass.
	lens bool
	// lamp gives the bar its glow in Now Playing (ui_light.go).
	lamp bool
	// wave shows the track's loudness along it behind the bar
	// (player.Wave), in Now Playing.
	wave  bool
	level barState
	// drops are the two of a 一起听 room, on Now Playing's bar
	// (ui_together_drops.go).
	drops togetherDrops
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// scrubTouch is how far over and under a progress bar it can be taken
// hold of.
const scrubTouch = 6

// scrubber shows how far the track is, and seeks where it is dragged or
// clicked: the bar thickens under the pointer, and its knob shows. With a
// smoke color, the bar is a comet while music plays: what has played is a
// streak brightening to the playhead, which glows and trails smoke that
// rises and fades, thicker as the music is louder.
func (a *app) scrubber(st *scrubState, track, fill style.Color, height float32, smoke style.Color) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// scrubLook is how a progress bar looks at a moment: its colors, how high
// it is and its bar thick, and how far in its knob, its smoke, the choruses
// as the pointer comes near and the name of the one under it are.
type scrubLook struct {
	track, fill, smoke style.Color
	height, thick      float32
	knob, smoking      float32
	choruses           []songChorus
	since              time.Time // when the choruses came
	near, named        float32
}

// drawScrub draws the progress bar st in r.
func (a *app) drawScrub(p painter, r ui.Rect, st *scrubState, k scrubLook) {
	pl := a.pl
	dur, pressed := pl.Duration().Seconds(), st.held
	track, fill, smoke, thick, knob, smoking, named := k.track, k.fill, k.smoke, k.thick, k.knob, k.smoking, k.named
	at := st.v
	if !st.active {
		at = pl.Position().Seconds()
	}
	frac := float32(0)
	if dur > 0 {
		frac = float32(min(1, max(0, at/dur)))
	}
	y := r.Y + (r.H-thick)/2
	head, cy := r.X+r.W*frac, r.Y+r.H/2
	// In a room, the listener's drop, gliding where the song jumped.
	drops := false
	if st == &a.npScrub && !st.active && !pressed {
		head, drops = a.stepTogetherDrops(p, st, r, head, dur)
	} else {
		st.drops.set = false
	}
	if st.wave {
		drawWave(p, r, head, cy, k.height, thick, pl)
	}
	p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
	// What has downloaded, a shade lighter.
	if got, ok := pl.Downloaded(); ok && float32(got) < 1 {
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W * float32(got), H: thick}, track, thick/2)
	}
	if len(k.choruses) > 0 {
		in := a.chorusAlpha(k.since, p.Now())
		if in < 1 {
			p.AnimationFrame()
		}
		for _, ch := range k.choruses {
			if x0, x1, ok := chorusSpan(ch, r.X, r.W, dur); ok {
				hot := k.near * 0.5
				if ch == st.chorusNamed {
					hot = max(hot, named)
				}
				drawChorus(p, x0, x1, y, thick, chorusColor(fill, smoke), in, hot)
			}
		}
	}
	played := ui.Rect{X: r.X, Y: y, W: max(thick, head-r.X), H: thick}
	if st.lamp {
		drawBarGlow(p, played, cy, a.glowColor, a.glowGain())
	}
	if smoking > 0.01 {
		lv, live := pl.Levels()
		st.level.step(p.Now(), lv, live)
		drawStreak(p, played, head, cy, thick, st.level.group(0, 6), fill, smoke, smoking)
	} else {
		p.Fill(played, fill, thick/2)
	}
	if drops {
		a.drawTogetherDrops(p, st, r, cy, fill, knob)
	} else if st.lens && knob > 0.01 {
		w, h := 30*knob, 18*knob
		p.Fill(ui.Rect{X: head - w/2, Y: cy - h/2, W: w, H: h}, white, h/2)
	} else if knob > 0.01 {
		d := 12 * knob
		p.Shadow(ui.Rect{X: head - d/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, d/2, 0, 1, 3, 0, style.RGBA(0, 0, 0, 0.3))
		p.Fill(ui.Rect{X: head - d/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, solid(fill), d/2)
	}
	if pressed || st.active {
		// Dragged, the time it would go to, to a tenth of a second,
		// over the knob.
		drawScrubTime(p, r, head, cy-max(thick, 12*knob)/2, at)
	} else if named > 0.01 {
		if x0, x1, ok := chorusSpan(st.chorusNamed, r.X, r.W, dur); ok {
			drawChorusName(p, r, (x0+x1)/2, cy-thick/2, st.chorusNamed, named)
		}
	}
	switch {
	case smoking > 0.01 && (pl.Playing() || smoking < 1):
		// The smoke drifts slowly, under a point a frame at 30 frames
		// a second, which show it smooth for a quarter of what a 120 Hz
		// display would draw.
		p.After(time.Second / 30)
	case pl.Playing() && !st.active && dur > 0:
		// Again when the fill has moved a pixel of the screen, which
		// takes a good part of a second, rather than every frame.
		perPixel := dur / float64(r.W*p.Scale())
		p.After(max(16*time.Millisecond, secs(perPixel)))
	}
}

// drawWave draws the loudness of the track playing along r as its
// waveform: an outline swelling over and under the bar where the music
// is loud and narrowing where it is quiet, measured against the track's
// own loudest, what has played (left of head) lighter; as far as it is
// measured yet.
func drawWave(p painter, r ui.Rect, head, cy, height, thick float32, pl *player.Player) {
	vals, filled := pl.Wave()
	if filled < 2 {
		if pl.Current() != nil {
			p.After(300 * time.Millisecond)
		}
		return
	}
	drawWaveOf(p, r, head, cy, height, thick, &vals, filled)
	if filled < player.WaveBuckets {
		// Measuring still: it fills in as it goes.
		p.After(250 * time.Millisecond)
	}
}

// drawWaveOf is drawWave of vals, measured as far as filled.
func drawWaveOf(p painter, r ui.Rect, head, cy, height, thick float32, vals *[player.WaveBuckets]float32, filled int) {
	// Against the loud parts of the song, not its one loudest moment,
	// which would flatten the rest.
	sorted := slices.Clone(vals[:filled])
	slices.Sort(sorted)
	loudest := sorted[int(0.97*float32(filled-1))]
	if loudest <= 0 {
		return
	}
	// Eased over its neighbors, for an outline rather than a comb, and
	// curved, for the swells and the quiet parts to stand apart.
	full := height + 16
	at := func(i int) (x, h float32) {
		var v, wsum float32
		for d, wt := range [5]float32{0.1, 0.2, 0.4, 0.2, 0.1} {
			if j := i + d - 2; j >= 0 && j < filled {
				v += vals[j] * wt
				wsum += wt
			}
		}
		v /= wsum
		k := float32(math.Pow(float64(clamp01(v/loudest)), 2.2))
		// The quiet goes thinner than the bar, the loud well over it.
		return r.X + r.W*(float32(i)+0.5)/player.WaveBuckets, 1.5 + k*(full-1.5)
	}
	var path ui.Path
	x0, h0 := at(0)
	path.MoveTo(r.X, cy-h0/2)
	path.LineTo(x0, cy-h0/2)
	for i := 1; i < filled; i++ {
		x, h := at(i)
		path.LineTo(x, cy-h/2)
	}
	for i := filled - 1; i >= 0; i-- {
		x, h := at(i)
		path.LineTo(x, cy+h/2)
	}
	path.LineTo(r.X, cy+h0/2).Close()
	p.FillPath(&path, white.Alpha(0.14))
	if head > r.X {
		p.Clip(ui.Rect{X: r.X, Y: cy - full, W: head - r.X, H: 2 * full}, 0, func() { p.FillPath(&path, white.Alpha(0.3)) })
	}
}

// drawScrubTime draws the time at, in seconds, in a little bubble over
// (x, top), kept within r's width.
func drawScrubTime(p painter, r ui.Rect, x, top float32, at float64) {
	// To the second, as the times either side show it (the user,
	// 1.3.7-test.6: tenths were more than anyone drags to).
	s := int(max(0, at))
	text := fmt.Sprintf("%d:%02d", s/60, s%60)
	sp := ui.Span{Text: text, Style: style.Of(style.FontSize(12), style.FontWeight(700), style.TextColor(white), style.FontFeatures("tnum"))}
	tw, th := p.MeasureText(200, sp)
	w, h := tw+16, th+8
	bx := min(max(x-w/2, r.X), r.X+r.W-w)
	b := ui.Rect{X: bx, Y: top - 8 - h, W: w, H: h}
	p.Shadow(b, h/2, 0, 2, 8, 0, style.RGBA(0, 0, 0, 0.3))
	p.Fill(b, style.RGBA(24, 24, 28, 0.92), h/2)
	p.RichText(b.X+8, b.Y+4, 200, sp)
}

// solid is c with no transparency: a knob's color, the bar not showing
// through it.
func solid(c style.Color) style.Color { return style.RGB(c.R, c.G, c.B) }

// drawStreak draws what has played, as music plays: a streak of light,
// brightest at its head, with the smoke of the head and its glow, swelling
// with the bass.
func drawStreak(p painter, played ui.Rect, head, cy, thick, bass float32, fill, smoke style.Color, smoking float32) {
	p.FillGradient(played, ui.LinearGradient{Angle: 90, Oklab: true,
		From: fill.Mix(smoke, smoking).Alpha(0.3), To: fill.Mix(smoke, 0.8*smoking)}, thick/2)
	drawSmoke(p, head, cy, p.Now(), bass, smoke, smoking)
	glow := 9 + 8*bass
	p.Shadow(ui.Rect{X: head, Y: cy}, 0, 0, 0, glow, 2.5+2.5*bass, smoke.Alpha(0.95*smoking))
	core := thick * (1 + 0.25*bass)
	p.Fill(ui.Rect{X: head - core/2, Y: cy - core/2, W: core, H: core}, white.Mix(smoke, 0.15).Alpha(smoking), core/2)
}

// Smoke from the playhead: wisps shed one after another, each drifting
// back along the bar and rising, growing and fading over its life. Where a
// wisp is follows from the time alone, so nothing is kept between frames.
const (
	smokeLife  = 1.4 // seconds
	smokeWisps = 36  // alive at once, at most
)

// drawSmoke draws the smoke of a playhead at (x, y) at now, thicker as
// loud (0 to 1) is higher, at opacity shown.
func drawSmoke(p painter, x, y float32, now time.Time, loud float32, color style.Color, shown float32) {
	t := float64(now.UnixMilli()) / 1000
	interval := smokeLife / smokeWisps
	first := math.Floor(t / interval)
	for j := range smokeWisps {
		k := first - float64(j)
		age := float32(t - k*interval)
		if age < 0 || age > smokeLife {
			continue
		}
		// A wisp of its own: how fast it drifts and rises, how it curls,
		// how large it grows. Quiet music sheds fewer of them.
		r := func(o float64) float32 { return lineRandom(k, o) }
		if r(5) > 0.6+0.4*loud {
			continue
		}
		f := age / smokeLife
		wx := x - age*(12+22*r(1))
		wy := y - age*(12+18*r(2)) + float32(math.Sin(float64(age)*(2.5+2*float64(r(3)))+float64(r(4))*2*math.Pi))*6*f
		size := 3 + f*(12+10*r(4))
		alpha := 0.5 * float32(math.Pow(float64(1-f), 1.4)) * shown * (0.75 + 0.5*loud)
		p.Shadow(ui.Rect{X: wx, Y: wy}, 0, 0, 0, size, size*0.45, color.Alpha(alpha))
	}
}

// tickTimes redraws the view as the times shown next change: clock rounds
// to the second, so the time played turns over at each half second, and
// the time left where what remains does (#602). Redrawn at whole seconds,
// a redraw between them, as the pointer moved, showed the next second half
// a second early, and the one after a second and a half later.
//
// left says the view shows the time left too; without it, as on the
// player bar, its turns are no cause to redraw, and the view redraws once a
// second rather than twice.
func (a *app) tickTimes(left bool) {
	panicStub()
}

// nextTimeTick is how long until clock shows another time played, pos, or
// another time left of dur, at speed, with a moment to spare.
func nextTimeTick(pos, dur time.Duration, speed float64) time.Duration {
	until := func(at time.Duration) time.Duration {
		// The next time pos is at at, past whole seconds.
		d := (at - pos%time.Second + time.Second) % time.Second
		if d == 0 {
			d = time.Second
		}
		return d
	}
	d := until(time.Second / 2)
	if dur > 0 {
		d = min(d, until(((dur-time.Second/2)%time.Second+time.Second)%time.Second))
	}
	if speed > 0 {
		d = time.Duration(float64(d) / speed)
	}
	return d + 10*time.Millisecond
}

// volumeButton is the speaker, which opens the volume in a popover above
// it, as an AppKit popover: a native slider standing up, the volume in
// percent over it. It opens as the pointer comes over the speaker, which
// shows that the wheel there turns it, and closes a moment after the
// pointer has left both; a click keeps it open until a click elsewhere.
func (a *app) volumeButton(color style.Color, size float32) {
	panicStub()
}

// hoverOpen is how a popover the pointer opens stays open: whether the
// pointer opened it rather than a click, and when the pointer was last
// over it or what opened it.
type hoverOpen struct {
	byHover bool
	at      time.Time
}

// volumeLinger is how long the volume stays after the pointer left it, for
// a pointer passing from the speaker up to the slider, or out a moment.
const volumeLinger = 350 * time.Millisecond

// popover holds the colors of a popover as AppKit draws them.
type popover struct {
	fill, edge, track, knob style.Color
}

func popoverColors(dark bool) popover {
	if dark {
		return popover{fill: style.Hex("#2b2b2e"), edge: style.RGBA(255, 255, 255, 0.14), track: style.RGBA(255, 255, 255, 0.16), knob: style.Hex("#ececec")}
	}
	return popover{fill: style.Hex("#f6f6f6"), edge: style.RGBA(0, 0, 0, 0.12), track: style.RGBA(0, 0, 0, 0.12), knob: style.Hex("#ffffff")}
}

// nativeVolumeSlider is a vertical slider as AppKit draws one: a thin
// track, filled with the accent from the foot to a round knob.
func (a *app) nativeVolumeSlider(pop popover) {
	panicStub()
}

// scrollVolume turns the volume up as the wheel or the fingers scroll up.
func (a *app) scrollVolume(ev ui.ScrollEvent) bool {
	panicStub()
	var r0 bool
	return r0
}

// volumeIcon is the speaker for volume v: silent, or with one or two waves.
func volumeIcon(v float64) *ui.SVG {
	switch {
	case v == 0:
		return iconMute
	case v < 0.4:
		return iconVolumeLow
	default:
		return iconVolume
	}
}

// muteButton is the speaker, which mutes and unmutes.
func (a *app) muteButton(color style.Color) {
	icon := iconVolume
	if a.volume == 0 {
		icon = iconMute
	}
	// TODO(mygo 1.0): iconButton no longer takes a context: give the key to the element it makes with .Key
	iconButton(icon, 16, color, "静音").OnClick(func() {
		a.toggleMute()
	})
}

func (a *app) toggleMute() {
	if a.volume > 0 {
		a.mutedFrom, a.volume = a.volume, 0
	} else if a.mutedFrom > 0 {
		a.volume = a.mutedFrom
	} else {
		a.volume = 0.5
	}
	a.pl.SetVolume(a.volume)
	a.keepVolume()
}

// transport is the row of controls: the play mode, previous, play, next.
func (a *app) transport(color, dim, on style.Color, size float32) {
	a.transportRow(color, dim, on, size, false)
}

// transportRow keeps only previous/play/next in a bar too narrow for the
// play mode (noMode): it moves to the details menu then, instead of
// squeezing the song's title. A compact bar keeps it: listeners missed
// 单曲循环 most of what a compact bar puts away.
func (a *app) transportRow(color, dim, on style.Color, size float32, noMode bool) {
	panicStub()
}

// modeIcon is the icon of play mode m.
func modeIcon(m player.PlayMode) *ui.SVG {
	switch m {
	case player.ModeLoop:
		return iconRepeat
	case player.ModeOne:
		return iconRepeat1
	case player.ModeShuffle:
		return iconShuffle
	}
	return iconOrder
}

// barNoModeWidth is the room in the player bar under which its play mode
// button moves into the details menu.
const barNoModeWidth = 620

// barCenteredMiddle is the least middle, controls over the progress, kept
// centered between sides of one width.
const barCenteredMiddle = 400

// The bar of glass floats as a capsule, its corners concentric with those of
// the cover it holds, in the room the bar along the foot takes: pages don't
// change for it.
const (
	glassBarSide  = 14
	glassBarFoot  = 12
	glassBarInset = 12 // around the cover
)

// playerBar runs along the foot of the content: what plays, its controls
// and its progress, and the volume. With LiquidGlass, it floats over the
// page as a capsule of glass, which what scrolls under it bends through.
func (a *app) playerBar() {
	panicStub()
}
