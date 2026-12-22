package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
	"github.com/nya-owo/cloudy/internal/music"
)

// The stage shows lyrics as Folia's classic visualizer does: one line at a
// time, its words scattered a little, each springing in as it is sung,
// lighting up with a glow, then settling and drifting. Everything follows
// from where playback is, so seeking shows the same frame playing would.

// wordShape is where a word sits and leans, the same for a line each time;
// last says it ends its line.
type wordShape struct {
	x, y, rotate, scale, drift float32
	margin                     float32
	last                       bool
}

// lineRandom is a small random number generator seeded by a line and a word,
// so a line is laid out the same way every time it shows.
func lineRandom(seed, offset float64) float32 {
	x := math.Sin(seed+offset) * 10000
	return float32(x - math.Floor(x))
}

// springStep is how far a critically-ish damped spring (stiffness 200,
// damping 20, Folia's) has gone towards its target t seconds after it set
// off: it overshoots a little and settles in about half a second.
func springStep(t float32) float32 {
	if t <= 0 {
		return 0
	}
	e := float32(math.Exp(-10 * float64(t)))
	return 1 - e*(float32(math.Cos(10*float64(t)))+float32(math.Sin(10*float64(t))))
}

func clamp01(v float32) float32 { return min(1, max(0, v)) }

func lerp(a, b, t float32) float32 { return a + (b-a)*t }

func easeOutCubic(t float32) float32 {
	t = clamp01(t)
	return 1 - (1-t)*(1-t)*(1-t)
}

// stageShapes lays out the words of a line at font size f.
func stageShapes(l *lyrics.Line, f float32) []wordShape {
	panicStub()
	var r0 []wordShape
	return r0
}

// spaceWords leaves room after each word, so that a word swelling as it
// is sung does not run into the next: half of each one's growth, and how
// far it is moved towards the next, as Folia spaces them, and gap.
func spaceWords(shapes []wordShape, widths []float32, gap float32) {
	for i := range shapes {
		grow := widths[i] * (shapes[i].scale*1.4 - 1) / 2
		next, toward := float32(0), float32(0)
		if i+1 < len(shapes) {
			next = widths[i+1] * (shapes[i+1].scale*1.4 - 1) / 2
			toward = shapes[i].x - shapes[i+1].x
		}
		shapes[i].margin = max(2*gap, grow+next+toward+gap)
	}
}

// stage shows the lyrics of tr on the whole stage.
func (a *app) stage(tr *music.Track, accent style.Color) {
	panicStub()
}

// stageBreak says the stage is in a long break before the line after
// cur, showing the interlude.
func stageBreak(lines []lyrics.Line, cur int, pos time.Duration) bool {
	return cur+1 < len(lines) && pos > lines[cur].End+time.Second && lines[cur+1].At-lines[cur].End > 4*time.Second
}

// stageFootRoom is the height along the stage's foot its lines keep clear
// of: the foot's 24, the line coming next at 14, with the translation at 18
// over it if one may show, and air above them.
func stageFootRoom(trans bool) float32 {
	room := float32(24 + 20 + 20)
	if trans {
		room += 26 + 8
	}
	return room
}

// stageNextFrame asks for the next frame of the stage as soon as it
// changes: at once while a word springs in or its glow changes, a few
// times a second while words only drift, and else when the next word is
// due, lead before it. Most of a song is the slow kind.
func stageNextFrame(lines []lyrics.Line, cur int, pos, lead time.Duration) {
	panicStub()
}

// stageLine shows the words of l as they are at pos, the whole line at
// opacity fade; room is where the lines show, for 云阶 to fit in.
func (a *app) stageLine(l *lyrics.Line, pos time.Duration, f, w, h float32, room ui.Rect, fade float32, accent style.Color) {
	panicStub()
}

// stageWord shows a word as it is at pos: waiting to be sung, being sung,
// or sung.
func (a *app) stageWord(word lyrics.Word, s wordShape, pos time.Duration, f float32, accent style.Color) {
	panicStub()
}

func (a *app) stageWordBody(word string, size, wordScale, blur float32, color style.Color) {
	panicStub()
}

// stageWordRasterSize keeps the ink size stable through the animation, with
// room for spring overshoot and the enclosing row's swell.
func stageWordRasterSize(size, wordScale float32) float32 {
	rasterSize := float32(128)
	switch {
	case size <= 32:
		rasterSize = 64
	case size <= 48:
		rasterSize = 96
	}
	peak := size * wordScale * 1.4 * 1.1
	switch {
	case peak*1.25 <= rasterSize:
		return rasterSize
	case peak*1.5 <= 128:
		return 128
	case peak*1.5 <= 160:
		return 160
	default:
		return 192
	}
}

// interlude shows three dots breathing through a break, filling as the
// next line nears.
func (a *app) interlude(pos, from, to time.Duration) {
	panicStub()
}
