package app

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
)

// 尺素 (#509) writes a song as a letter. Before it starts, every line is
// laid out on a page as Folia's 浮名 lays it (fume/fumeArticleLayout.ts):
// in a shuffled order, each line dropped into the shortest of a few
// columns, a chorus line spanning two, each sized to fit its column on one
// row. Nothing of it shows yet. A camera moves to where the singing is,
// and there each character is written where it was laid, rising into
// place behind a text caret that blinks while the singing rests. A line
// sung fades to a trace of ink, and halfway through the last line the
// camera draws back to show the whole page, the traces coming back for it
// to be read.
//
// The page is laid out in the pixels of the stage, as Folia's is, then set
// chisuWorld times larger: the camera never shows a line larger than it
// was shaped, only smaller (a Painter draws glyphs rasterized at their own
// size, scaled by its transform), and far out, over the whole page, lines
// are drawn from smaller copies (chisuLods).

// chisuTune is what the 律动效果 menu sets of 尺素; the zero value is its
// default.
type chisuTune struct {
	Caret      string `json:"caret,omitempty"`  // "" a bar, "block", "under", "none"
	Move       string `json:"move,omitempty"`   // "" glides, "step"
	Appear     string `json:"appear,omitempty"` // "" rises, "fade", "pop"
	Trace      string `json:"trace,omitempty"`  // what a line sung keeps: "" faint, "none", "mid", "deep"
	Order      string `json:"order,omitempty"`  // "" shuffled, "sung" in the order sung
	Follow     string `json:"follow,omitempty"` // "" the caret, "line" the line
	Camera     string `json:"camera,omitempty"` // "" its own pace, "slow", "fast"
	NoOverview bool   `json:"noOverview,omitempty"`
}

// trace is the opacity a line sung fades to.
func (t chisuTune) trace() float32 {
	switch t.Trace {
	case "none":
		return 0
	case "mid":
		return 0.08
	case "deep":
		return 0.15
	}
	return 0.04
}

// pace is how fast the camera follows, as a multiple of its own.
func (t chisuTune) pace() float32 {
	switch t.Camera {
	case "slow":
		return 0.6
	case "fast":
		return 1.6
	}
	return 1
}

const (
	// chisuWorld is how much larger than the stage's pixels the page is
	// set: Folia frames a line at most 2.2 times its size; 0.75 of that
	// for a line to take less of the stage than Folia's, as the preview
	// the owner chose had it.
	chisuWorld = 2.2
	chisuFrame = 0.75
	// chisuLead is how long before its line the caret waits where it
	// begins.
	chisuLead = 350 * time.Millisecond
	// chisuFresh is how long a character written keeps the accent.
	chisuFresh  = 900 * time.Millisecond
	chisuWeight = 800
)

// chisuLods are the sizes, as parts of the full one, lines are also
// shaped at, for the camera far out.
var chisuLods = [...]float32{0.5, 0.25, 0.125}

// A chisuGlyph is a character of a line: when it is written, its UTF-16
// range in the line's text, and where it lies in the line's layout.
type chisuGlyph struct {
	at     time.Duration
	lo, hi int
	r      ui.Rect
}

// TODO(mygo 1.0): a *ui.TextLayout is made by ui.ShapeText(s, style, width) (p.ShapeText in a Draw) and painted with p.Text(l, x, y, color); its Width, Height and Lines are fields, Caret and CaretAt return (x, y, h), IndexAt and PositionAt take (x, y), and its offsets count runes, not UTF-16 units
// A chisuBlock is a line on the page, in the page's units.
type chisuBlock struct {
	line       int
	text       string
	x, y, w, h float32
	size       float32
	font       ui.Font
	lay        *ui.TextLayout
	lods       [len(chisuLods)]*ui.TextLayout
	g          []chisuGlyph
	from, pass time.Duration // when the caret comes, and when the line starts to fade
}

// chisuKey is what a page depends on: the lines shown, by the slice they
// are in, as shownLyrics tells them apart (a version timed by the word
// that comes after the plain one is another), the song's length, the
// stage's size, by steps, and how it is set.
type chisuKey struct {
	head   *lyrics.Line
	n      int
	end    time.Duration
	w, h   int
	family string
	order  string
}

// A chisuPage is a song's lines laid out, in the order they are sung.
type chisuPage struct {
	key        chisuKey
	blocks     []*chisuBlock
	paper      ui.Rect // what is written on it, all of it
	overviewAt time.Duration
}

// chisuCam is where the camera and the caret are, frame to frame.
type chisuCam struct {
	set         bool
	key         chisuKey
	at          time.Time
	pos         time.Duration
	x, y, s     float32
	cx, cy      float32
	line, typed int
	typedAt     time.Time
}

// chisuText is the text of l as its words have it.
func chisuText(l *lyrics.Line) string {
	if len(l.Words) == 0 {
		return l.Text
	}
	var b strings.Builder
	for _, w := range l.Words {
		b.WriteString(w.Text)
	}
	return b.String()
}

// chisuHash is FNV-1a, for the page's seeded choices.
func chisuHash(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// chisuSeeded is a number from 0 to 1 that seed always gives, Folia's
// seeded().
func chisuSeeded(seed string) float32 { return float32(chisuHash(seed)%10000) / 10000 }

// pageFor returns lines of a song end long laid out for a stage w by h,
// laid out again only when what the page depends on changes.
func (a *app) chisuPageFor(lines []lyrics.Line, end time.Duration, w, h float32) *chisuPage {
	key := chisuKey{n: len(lines), end: end, w: int(w/40) * 40, h: int(h/40) * 40, family: a.lyricFamily(), order: a.settings.Chisu.Order}
	if len(lines) > 0 {
		key.head = &lines[0]
	}
	if a.chisu != nil && a.chisu.key == key {
		return a.chisu
	}
	a.chisu = layoutChisu(lines, float32(max(key.w, 320)), float32(max(key.h, 240)), key)
	return a.chisu
}

// chisuEntry is a line to place: its index, text and measures.
type chisuEntry struct {
	line   int
	text   string
	n      int     // characters, not counting spaces
	words  int     // timed words
	w100   float32 // its width on one row at size 100
	chorus bool    // sung more than once
}

// layoutChisu lays lines out as Folia's buildArticleLayout does, for a
// stage w by h.
func layoutChisu(lines []lyrics.Line, w, h float32, key chisuKey) *chisuPage {
	panicStub()
	var r0 *chisuPage
	return r0
}

// chisuPlace places entries in cols columns of a paper paperW wide, at
// density dens, and returns how tall the page comes out, in the stage's
// pixels; with place, it shapes each line and gives it its block.
func chisuPlace(entries []chisuEntry, lines []lyrics.Line, w, h, paperW float32, cols int, dens float32, order []int, key chisuKey, place func(*chisuBlock)) float32 {
	gap := paperW * 0.0115
	switch {
	case cols >= 4:
		gap = paperW * 0.0065
	case cols == 3:
		gap = paperW * 0.0085
	}
	gap = clampF(float32(math.Round(float64(gap))), 6, 14)
	colW := (paperW - gap*float32(cols-1)) / float32(cols)
	mx, my := max(w*0.86, 280), max(h*0.82, 220)
	heights := make([]float32, cols)
	for i := range heights {
		heights[i] = my
	}
	tie, heroTie := 0, 0
	for bi, oi := range order {
		e := entries[oi]
		hero := chisuHero(e, bi, len(order))
		span := 1
		if hero && cols > 1 {
			span = 2
		}
		bw := colW
		if hero {
			switch {
			case cols == 1:
				bw = paperW
			case cols == 2:
				bw = colW*1.5 + gap*0.5
			default:
				bw = colW*2 + gap
			}
		}
		// Folia's size: as large as its density allows, no larger than
		// fits one row.
		dsty := float32(e.n) + float32(e.words)*1.4
		var base, lo, hi float32
		if hero {
			base, lo, hi = bw/max(float32(math.Sqrt(float64(dsty)))*1.5, 4.5), 24, 54
		} else {
			base, lo, hi = bw/max(float32(math.Sqrt(float64(dsty)))*2.25, 7), 14, 28
		}
		fit := bw * 0.97 * 100 / e.w100
		// In whole pixels: each size is another font for the text system
		// to keep.
		size := float32(math.Floor(float64(clampF(min(base*dens, fit), lo, hi))))
		lh := float32(math.Round(float64(size * 1.1)))
		rows := max(1, int(math.Ceil(float64(e.w100*size/100/bw))))
		var b *chisuBlock
		if place != nil {
			b = shapeChisu(&lines[e.line], e.line, e.text, size, bw, key.family, key.end)
			rows = max(1, int(math.Round(float64(b.h/chisuWorld/lh))))
		}
		bh := float32(rows) * lh
		bgap := max(float32(math.Round(float64(lh*0.08))), 2)
		if hero {
			bgap = max(float32(math.Round(float64(lh*0.2))), 6)
		}
		var x, y float32
		switch {
		case span > 1:
			bestH, starts := float32(math.MaxFloat32), []int{}
			for s := 0; s <= cols-span; s++ {
				covered := float32(0)
				for c := s; c < s+span; c++ {
					covered = max(covered, heights[c])
				}
				if covered < bestH {
					bestH, starts = covered, []int{s}
				} else if covered == bestH {
					starts = append(starts, s)
				}
			}
			s := starts[heroTie%len(starts)]
			heroTie++
			x, y = mx+float32(s)*(colW+gap), bestH
			for c := s; c < s+span; c++ {
				heights[c] = y + bh + bgap
			}
		case hero:
			y = heights[0]
			for _, v := range heights {
				y = max(y, v)
			}
			x = mx
			heights[0] = y + bh + bgap
		default:
			low := heights[0]
			for _, v := range heights {
				low = min(low, v)
			}
			var cand []int
			for c, v := range heights {
				if v == low {
					cand = append(cand, c)
				}
			}
			c := cand[tie%len(cand)]
			tie++
			x, y = mx+float32(c)*(colW+gap), heights[c]
			heights[c] = y + bh + bgap
		}
		if b != nil {
			b.x, b.y = x*chisuWorld, y*chisuWorld
			place(b)
		}
	}
	top := my
	for _, v := range heights {
		top = max(top, v)
	}
	return top + my
}

// chisuOrder is the order entries are placed in, in cols columns of a
// paper paperW wide: shuffled, as Folia shuffles them, by a seed of each
// line, or as sung.
func chisuOrder(entries []chisuEntry, cols int, paperW float32, key chisuKey) []int {
	order := make([]int, len(entries))
	for i := range order {
		order[i] = i
	}
	if key.order != "" {
		return order
	}
	seeds := make([]float32, len(entries))
	for i, e := range entries {
		seeds[i] = chisuSeeded(key.family + ":" + strconv.Itoa(cols) + ":" + strconv.Itoa(int(paperW)) + ":" + strconv.Itoa(e.line) + ":" + e.text)
	}
	sort.SliceStable(order, func(i, j int) bool { return seeds[order[i]] < seeds[order[j]] })
	return order
}

// chisuHero says whether a line is set large: a chorus line short enough,
// or, as Folia picks them, a line of fair length near the middle, every
// sixth or now and then.
func chisuHero(e chisuEntry, i, n int) bool {
	if e.chorus && e.n <= 22 {
		return true
	}
	centered := abs32(float32(i)-float32(n)/2) / float32(max(n, 1))
	return e.n >= 4 && e.n <= 28 && centered < 0.72 && ((i+1)%6 == 0 || chisuSeeded(e.text+":"+strconv.Itoa(i)) > 0.965)
}

// shapeChisu shapes line l, the i-th, at size (the stage's pixels) in a
// column bw wide, and times each of its characters, all before end, the
// song's, if its words were spread over a time guessed.
func shapeChisu(l *lyrics.Line, i int, text string, size, bw float32, family string, end time.Duration) *chisuBlock {
	panicStub()
	var r0 *chisuBlock
	return r0
}

// done is when the last character of b is written.
func (b *chisuBlock) done() time.Duration { return b.g[len(b.g)-1].at }

// written is how many characters of b are written at pos.
func (b *chisuBlock) written(pos time.Duration) int {
	return sort.Search(len(b.g), func(k int) bool { return b.g[k].at > pos })
}

// TODO(mygo 1.0): a *ui.TextLayout is made by ui.ShapeText(s, style, width) (p.ShapeText in a Draw) and painted with p.Text(l, x, y, color); its Width, Height and Lines are fields, Caret and CaretAt return (x, y, h), IndexAt and PositionAt take (x, y), and its offsets count runes, not UTF-16 units
// lod returns b shaped at part f of its size.
func (b *chisuBlock) lod(k int) *ui.TextLayout {
	panicStub()
	var r0 *ui.TextLayout
	return r0
}

// chisuStage shows the page of lines, filling the stage, at pos. The page
// is painted frame by frame; what is built round it, the translation
// along the foot, is built again as each line comes.
func (a *app) chisuStage(lines []lyrics.Line, pos time.Duration, accent style.Color) {
	panicStub()
}

// paintChisu paints page in r as it is now, moving the camera and the
// caret on by the time since the last frame.
func (a *app) paintChisu(p *ui.Painter, r ui.Rect, page *chisuPage, accent style.Color) {
	if page == nil || len(page.blocks) == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	tune := a.settings.Chisu
	now := p.Now()
	pos := a.lyricNow(now, a.pl)
	cam := &a.chisuCam
	// Lite motion fades only: the camera and the caret go where they are
	// at once, and characters fade in.
	still := a.motion != motionFull

	cur := -1
	for k, b := range page.blocks {
		if b.from <= pos {
			cur = k
		}
	}
	// The caret: just past the last character written of the line now.
	cb := page.blocks[max(cur, 0)]
	n := cb.written(pos)
	var caret ui.Rect
	nextW := float32(0)
	if n == 0 {
		g := cb.g[0].r
		caret = ui.Rect{X: cb.x + g.X, Y: cb.y + g.Y, H: g.H}
	} else {
		g := cb.g[n-1].r
		caret = ui.Rect{X: cb.x + g.X + g.W, Y: cb.y + g.Y, H: g.H}
	}
	if n < len(cb.g) && cb.g[n].r.Y == caret.Y-cb.y {
		nextW = cb.g[n].r.W
	}
	if caret.H <= 0 {
		caret.H = cb.size * 1.1
	}

	// Where the camera goes: the caret, a little ahead; or the line; or,
	// halfway through the last line, the whole page.
	overview := !tune.NoOverview && page.overviewAt > 0 && pos >= page.overviewAt
	lhPx := cb.size * 1.1 / chisuWorld
	ts := clampF(min(r.W, r.H)*0.115/lhPx, 0.88, 2.2) * chisuFrame / chisuWorld
	var tx, ty float32
	switch {
	case overview:
		ts = min(r.W*0.92/page.paper.W, r.H*0.86/page.paper.H)
		tx, ty = page.paper.X+page.paper.W/2, page.paper.Y+page.paper.H/2
	case tune.Follow == "line":
		tx, ty = cb.x+min(cb.w, r.W/ts*0.8)/2, cb.y+cb.h/2
	default:
		tx, ty = caret.X+cb.size*1.2, caret.Y+caret.H/2
	}

	dt := float32(now.Sub(cam.at).Seconds())
	// Sought, as far as two lines on or any line back: the camera is where
	// the singing is at once.
	jumped := pos < cam.pos-200*time.Millisecond || pos > cam.pos+1500*time.Millisecond ||
		cam.set && cam.line >= 0 && (cur < cam.line || cur > cam.line+1)
	if !cam.set || cam.key != page.key || jumped || still || dt > 1 {
		cam.x, cam.y, cam.s = tx, ty, ts
		cam.cx, cam.cy = caret.X, caret.Y
		cam.line, cam.typed, cam.typedAt = cur, n, now.Add(-time.Second)
		cam.set, cam.key = true, page.key
	} else {
		dt = clampF(dt, 0, 0.1)
		rate := float32(2.6)
		if overview {
			rate = 1.1
		}
		k := 1 - float32(math.Exp(-float64(dt*rate*tune.pace())))
		// A long way across the page, it draws back on the way, as
		// Folia's flight bridge does.
		s := ts
		if d := float32(math.Hypot(float64(tx-cam.x), float64(ty-cam.y))); !overview && d > 0 {
			s = min(ts, r.W*0.55/d)
			// Keep a distant move from drawing back too far.
			s = max(s*0.75, ts+(s-ts)*float32(a.stageAmp()))
		}
		cam.x += (tx - cam.x) * k
		cam.y += (ty - cam.y) * k
		cam.s += (s - cam.s) * min(1, k*1.4)
	}
	cam.at, cam.pos = now, pos
	if cur != cam.line || n > cam.typed {
		cam.typedAt = now
	}
	cam.line, cam.typed = cur, n

	ov := float32(0)
	if !tune.NoOverview && page.overviewAt > 0 {
		ov = easeOutCubic(float32((pos - page.overviewAt).Seconds()) / 1.6)
	}
	trace := tune.trace()
	view := ui.Translation(-cam.x, -cam.y).Then(ui.Scaling(cam.s, cam.s)).Then(ui.Translation(r.X+r.W/2, r.Y+r.H/2))
	x0, x1 := cam.x-r.W/2/cam.s, cam.x+r.W/2/cam.s
	y0, y1 := cam.y-r.H/2/cam.s, cam.y+r.H/2/cam.s
	p.Clip(r, 0, func() {
		p.Transform(view.Around(0, 0), func() {
			for _, b := range page.blocks {
				if b.x > x1 || b.x+b.w < x0 || b.y-b.size > y1 || b.y+b.h+b.size < y0 {
					continue
				}
				appear := tune.Appear
				if still && appear == "" {
					appear = "fade"
				}
				a.paintChisuBlock(p, b, pos, cam.s, trace, ov, accent, white, appear, a.settings.StageSparks && !still)
			}
			// The caret, flying with the camera between lines, gliding or
			// stepping along one.
			if cur >= 0 && !overview && tune.Caret != "none" {
				far := abs32(caret.Y-cam.cy) > caret.H*1.5 || abs32(caret.X-cam.cx) > cb.size*8
				switch {
				case still || (tune.Move == "step" && !far):
					cam.cx, cam.cy = caret.X, caret.Y
				case far:
					k := 1 - float32(math.Exp(-float64(dt)/0.16))
					cam.cx += (caret.X - cam.cx) * k
					cam.cy += (caret.Y - cam.cy) * k
				case caret.Y != cam.cy:
					cam.cx, cam.cy = caret.X, caret.Y
				default:
					cam.cx += (caret.X - cam.cx) * (1 - float32(math.Exp(-float64(dt)/0.045)))
				}
				if chisuCaretOn(now.Sub(cam.typedAt)) {
					paintChisuCaret(p, tune.Caret, cam.cx, cam.cy, caret.H, cb.size, nextW, cam.s, accent)
				}
			}
		})
	})

	a.chisuNextFrame(p, page, cur, n, pos, overview, abs32(tx-cam.x)*cam.s > 0.5 || abs32(ty-cam.y)*cam.s > 0.5 || abs32(ts-cam.s) > 0.001 ||
		(abs32(caret.X-cam.cx)+abs32(caret.Y-cam.cy))*cam.s > 0.5, now.Sub(cam.typedAt))
}

// chisuNextFrame asks for the next frame of page as soon as it changes:
// at once while the camera or the caret moves, a character comes in or a
// line fades; else when the next character is due, or the caret blinks,
// since it was last moved.
func (a *app) chisuNextFrame(p *ui.Painter, page *chisuPage, cur, n int, pos time.Duration, overview, moving bool, since time.Duration) {
	if moving {
		p.AnimationFrame()
		return
	}
	wait := time.Duration(-1)
	soon := func(d time.Duration) {
		if d > 0 && (wait < 0 || d < wait) {
			wait = d
		}
	}
	if a.pl.Playing() {
		if ov := pos - page.overviewAt; !a.settings.Chisu.NoOverview && ov >= 0 && ov < 1600*time.Millisecond {
			p.AnimationFrame()
			return
		}
		for k := max(cur-2, 0); k < len(page.blocks) && k <= cur+1; k++ {
			b := page.blocks[k]
			if m := b.written(pos); m > 0 && pos-b.g[m-1].at < chisuFresh || pos >= b.pass && pos < b.pass+1200*time.Millisecond {
				p.AnimationFrame()
				return
			}
			soon(b.pass - pos)
			soon(b.from - pos)
		}
		if cur >= 0 && n < len(page.blocks[cur].g) {
			soon(page.blocks[cur].g[n].at - pos)
		}
		soon(page.overviewAt - pos)
	}
	if a.settings.Chisu.Caret != "none" && !overview && cur >= 0 {
		soon(chisuBlinkWait(since))
	}
	if wait > 0 {
		p.RepaintAfter(wait)
	}
}

// chisuCaretOn says whether the caret shows, since the last character was
// written: steady for half a second, then blinking every 530 ms, as a text
// field's does.
func chisuCaretOn(since time.Duration) bool {
	if since < 500*time.Millisecond {
		return true
	}
	return ((since-500*time.Millisecond)/(530*time.Millisecond))%2 == 0
}

// chisuBlinkWait is how long until the caret next shows or hides.
func chisuBlinkWait(since time.Duration) time.Duration {
	if since < 500*time.Millisecond {
		return 500*time.Millisecond - since
	}
	return 530*time.Millisecond - (since-500*time.Millisecond)%(530*time.Millisecond)
}

// paintChisuBlock paints what is written of b at pos: what is settled at
// once, row by row, and each character still coming in on its own.
func (a *app) paintChisuBlock(p *ui.Painter, b *chisuBlock, pos time.Duration, scale, trace, ov float32, accent, white style.Color, appear string, sparks bool) {
	panicStub()
}

// chisuSparks throws a few short streaks off a character as it is
// written, t of the way through.
func chisuSparks(p *ui.Painter, cx, cy, size, t float32, seed float64, scale float32, accent style.Color) {
	out := easeOutCubic(t)
	for i := range 6 {
		an := (float64(i) + float64(lineRandom(seed, float64(i)))) * math.Pi / 3
		dx, dy := float32(math.Cos(an)), float32(math.Sin(an))
		r0 := size*0.4 + size*0.6*out
		r1 := r0 + size*0.25*(1-t)
		p.Line(cx+dx*r0, cy+dy*r0, cx+dx*r1, cy+dy*r1, 2/scale, accent.Alpha(0.8*(1-t)))
	}
}

// paintChisuCaret paints the caret of shape at x, on a row from y down h,
// in text of size, before a character nextW wide (0 for none).
func paintChisuCaret(p *ui.Painter, shape string, x, y, h, size, nextW, scale float32, accent style.Color) {
	w := nextW
	if w <= 0 {
		w = size * 0.6
	}
	switch shape {
	case "block":
		p.Fill(ui.Rect{X: x + 2/scale, Y: y + h*0.14, W: w, H: h * 0.72}, accent.Alpha(0.7), 2/scale)
	case "under":
		p.Fill(ui.Rect{X: x + 2/scale, Y: y + h*0.84, W: w, H: max(3/scale, size*0.07)}, accent, 1/scale)
	default:
		p.Fill(ui.Rect{X: x + 2/scale, Y: y + h*0.14, W: max(3/scale, size*0.06), H: h * 0.72}, accent, 1/scale)
	}
}

// chisuMenu is the part of the 律动效果 menu that sets 尺素.
func (a *app) chisuMenu() []menuAction {
	t := &a.settings.Chisu
	set := func(field *string, v string) func() {
		return func() {
			*field = v
			a.settings.save()
		}
	}
	pick := func(label string, field *string, choices [][2]string) menuAction {
		var opts []menuAction
		note := ""
		for _, ch := range choices {
			if *field == ch[0] {
				note = ch[1]
			}
			opts = append(opts, menuAction{label: ch[1], checked: *field == ch[0], do: set(field, ch[0])})
		}
		return menuAction{label: label, note: note, sub: [][]menuAction{opts}}
	}
	return []menuAction{
		pick("光标", &t.Caret, [][2]string{{"", "竖线"}, {"block", "方块"}, {"under", "下划线"}, {"none", "不显示"}}),
		pick("光标移动", &t.Move, [][2]string{{"", "滑行"}, {"step", "逐格"}}),
		pick("出字", &t.Appear, [][2]string{{"", "上浮淡入"}, {"fade", "淡入"}, {"pop", "直接出现"}}),
		pick("唱过的字迹", &t.Trace, [][2]string{{"none", "不留"}, {"", "淡"}, {"mid", "中"}, {"deep", "浓"}}),
		pick("排版顺序", &t.Order, [][2]string{{"", "打乱"}, {"sung", "按演唱顺序"}}),
		pick("镜头跟随", &t.Follow, [][2]string{{"", "光标"}, {"line", "整句"}}),
		pick("镜头速度", &t.Camera, [][2]string{{"slow", "慢"}, {"", "适中"}, {"fast", "快"}}),
		{label: "结尾全文总览", checked: !t.NoOverview, do: func() {
			t.NoOverview = !t.NoOverview
			a.settings.save()
		}},
	}
}
