package app

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sceneG draws a frame of 换景: the stage W by H, at t seconds into the
// song.
type sceneG struct {
	p     *ui.Painter
	W, H  float64
	t     float64
	a     float64 // the opacity of what is drawn, multiplied in
	still bool    // reduced motion: words fade in where they stand, the sets still
	off   bool    // no motion: words and sets cut in
	plan  *scenePlan
	group int
	from  int // the group the section before was shown in
	// lyricA is how much the words show: little, under a hot comment.
	lyricA float64
	pal    scenePal
	art    *artwork
	sp     *sceneSprites
	beat   float64 // how strongly the beat shows, 0 to 1
	// cur is the move what is drawn takes to the stage, g.in's together;
	// box, while boxing, grows to hold the words drawn, on the stage.
	cur    sim
	box    [4]float64
	boxing bool
	// panned tells that the shot drawn has panels: its words are drawn
	// again cut to them, and the GPU cuts only the innermost turned clip
	// itself (a turned one in another is a mask rasterized each frame).
	panned bool
	// letters, when a set gives it, draws the main word in the set's own
	// type, in place of word; misreg, when not clear, prints every word a
	// second time in it, a little off, as a press out of register does.
	letters func(it *sceneItem, x, y, rot, k float64, c style.Color)
	misreg  style.Color
}

// A sim is a move, turn and uniform scale: a point goes to (x, y) plus
// it turned by r radians and scaled by s.
type sim struct{ x, y, r, s float64 }

func simT(x, y float64) sim { return sim{x: x, y: y, s: 1} }

// of is a after b: b applies first.
func (a sim) of(b sim) sim {
	c, sn := math.Cos(a.r), math.Sin(a.r)
	return sim{x: a.x + a.s*(c*b.x-sn*b.y), y: a.y + a.s*(sn*b.x+c*b.y), r: a.r + b.r, s: a.s * b.s}
}

func (a sim) inv() sim {
	s := 1 / a.s
	c, sn := math.Cos(-a.r), math.Sin(-a.r)
	return sim{x: -s * (c*a.x - sn*a.y), y: -s * (sn*a.x + c*a.y), r: -a.r, s: s}
}

func (a sim) apply(x, y float64) (float64, float64) {
	c, sn := math.Cos(a.r), math.Sin(a.r)
	return a.x + a.s*(c*x-sn*y), a.y + a.s*(sn*x+c*y)
}

// TODO(mygo 1.0): ui.Transform is ui.Matrix in 1.0, whose zero value collapses the plane (ui.Transform{} was no transform): start from ui.Identity; p.Transform takes the origin as m.Around(x, y); 3D is an element's s.Pose(s.Transform{…}) or s.RotateX/s.RotateY/s.TranslateZ/s.Perspective
func (a sim) transform() ui.Matrix {
	return ui.Scaling(f32(a.s), f32(a.s)).Then(ui.Rotation(f32(a.r * 180 / math.Pi))).Then(ui.Translation(f32(a.x), f32(a.y)))
}

func f32(v float64) float32 { return float32(v) }

// in draws fn moved by f.
func (g *sceneG) in(f sim, fn func()) {
	panicStub()
}

// at is the move what is drawn now takes to the stage.
// amp is how far things move, at the animation intensity chosen.
func (g *sceneG) amp() float64 {
	if g.plan == nil || g.plan.amp == 0 {
		return 1
	}
	return g.plan.amp
}

func (g *sceneG) at() sim {
	if g.cur.s == 0 {
		return sim{s: 1}
	}
	return g.cur
}

// boxed returns the box on the stage of the words fn draws, empty when it
// draws none.
func (g *sceneG) boxed(fn func()) [4]float64 {
	g.box, g.boxing = [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}, true
	fn()
	g.boxing = false
	return g.box
}

// clipIn clips what fn draws, where it is, to the rounded rect r in the
// frame f.
func (g *sceneG) clipIn(f sim, r ui.Rect, radius float64, fn func()) {
	if f.s <= 0 {
		return
	}
	g.in(f, func() { g.p.Clip(r, f32(radius), func() { g.in(f.inv(), fn) }) })
}

// withAlpha draws fn k as opaque.
func (g *sceneG) withAlpha(k float64, fn func()) {
	saved := g.a
	g.a *= clamp(k, 0, 1)
	if g.a > 0.002 {
		fn()
	}
	g.a = saved
}

func (g *sceneG) col(c style.Color) style.Color { return c.Alpha(f32(g.a)) }

func (g *sceneG) rect(x, y, w, h float64, c style.Color) {
	g.grow(x, y, w, h)
	g.p.Fill(ui.Rect{X: f32(x), Y: f32(y), W: f32(w), H: f32(h)}, g.col(c), 0)
}

func (g *sceneG) rrect(x, y, w, h, r float64, c style.Color) {
	g.grow(x, y, w, h)
	g.p.Fill(ui.Rect{X: f32(x), Y: f32(y), W: f32(w), H: f32(h)}, g.col(c), f32(r))
}

func (g *sceneG) circle(x, y, r float64, c style.Color) {
	g.p.Fill(ui.Rect{X: f32(x - r), Y: f32(y - r), W: f32(2 * r), H: f32(2 * r)}, g.col(c), f32(r))
}

func (g *sceneG) ring(x, y, r, width float64, c style.Color) {
	panicStub()
}

func (g *sceneG) line(x0, y0, x1, y1, width float64, c style.Color) {
	g.p.Line(f32(x0), f32(y0), f32(x1), f32(y1), f32(width), g.col(c))
}

// fillBg fills the stage and a margin around it, for the camera's moves
// not to show its edges.
func (g *sceneG) fillBg(c style.Color) {
	g.rect(-g.W*0.15, -g.H*0.15, g.W*1.3, g.H*1.3, c)
}

// A scenePan is a panel a composition puts under the words: the words
// over it are drawn again in the panel's colors.
type scenePan struct {
	f      sim
	r      ui.Rect
	radius float64
}

func pan(f sim, x, y, w, h, radius float64) scenePan {
	return scenePan{f: f, r: ui.Rect{X: f32(x), Y: f32(y), W: f32(max(w, 0)), H: f32(max(h, 0))}, radius: radius}
}

func (g *sceneG) fillPan(p scenePan, c style.Color) {
	g.in(p.f, func() { g.p.Fill(p.r, g.col(c), f32(p.radius)) })
}

// The words are measured at sceneRef, in the lyrics' font, and drawn
// from a shaping at the smallest of sceneTiers that is no smaller than
// they show, since a glyph scaled up past its shaping blurs and jags.
const (
	sceneRef    = 100
	sceneWeight = 800
)

var sceneTiers = [...]float64{sceneRef, sceneRef * 2, sceneRef * 4}

// sceneMaxPx is the biggest a tier is shaped in device pixels: DirectWrite
// gives no glyph image from about 600 pixels up, and the word would vanish.
const sceneMaxPx = 512

// TODO(mygo 1.0): a *ui.TextLayout is made by ui.ShapeText(s, style, width) (p.ShapeText in a Draw) and painted with p.Text(l, x, y, color); its Width, Height and Lines are fields, Caret and CaretAt return (x, y, h), IndexAt and PositionAt take (x, y), and its offsets count runes, not UTF-16 units
// A sceneText is some text measured at sceneRef: w wide, its baseline
// base under its top; lays holds its shaping at each tier, made when
// first drawn that big.
type sceneText struct {
	s, family string
	lays      [len(sceneTiers)]*ui.TextLayout
	w, base   float64
}

// size makes the plan's layouts for a stage w by h in family, at the
// animation's amplitude amp, again if one changed.
func (p *scenePlan) size(w, h float64, family string, amp float64) {
	if p.w == w && p.h == h && p.family == family && p.amp == amp {
		return
	}
	if p.family != family {
		p.texts, p.flashes = nil, nil
	}
	p.w, p.h, p.family, p.amp = w, h, family, amp
	for si := range p.secs {
		for _, s := range p.secs[si].shots {
			s.lays = [sceneSets]*sceneLayout{}
		}
	}
}

func (p *scenePlan) text(s string) *sceneText {
	if t, ok := p.texts[s]; ok {
		return t
	}
	if p.texts == nil {
		p.texts = map[string]*sceneText{}
	}
	t := p.shape(s)
	p.texts[s] = t
	return t
}

// flash is text shown only for a moment, a scramble's passing letters:
// a few are kept, apart from the song's words.
func (p *scenePlan) flash(s string) *sceneText {
	if t, ok := p.texts[s]; ok {
		return t
	}
	if t, ok := p.flashes[s]; ok {
		return t
	}
	if p.flashes == nil || len(p.flashes) >= 64 {
		p.flashes = map[string]*sceneText{}
	}
	t := p.shape(s)
	p.flashes[s] = t
	return t
}

func (p *scenePlan) shape(s string) *sceneText {
	panicStub()
	var r0 *sceneText
	return r0
}

// TODO(mygo 1.0): a *ui.TextLayout is made by ui.ShapeText(s, style, width) (p.ShapeText in a Draw) and painted with p.Text(l, x, y, color); its Width, Height and Lines are fields, Caret and CaretAt return (x, y, h), IndexAt and PositionAt take (x, y), and its offsets count runes, not UTF-16 units
// at is t's shaping for drawing it size big at scale device pixels a DIP,
// and that shaping's size.
func (t *sceneText) at(size, scale float64) (*ui.TextLayout, float64) {
	i := 0
	// A little past a tier still looks sharp, and keeps an ordinary
	// line off the bigger shapings.
	for i < len(sceneTiers)-1 && size > sceneTiers[i]*1.12 && sceneTiers[i+1]*scale <= sceneMaxPx {
		i++
	}
	if t.lays[i] == nil {
		t.lays[i] = ui.ShapeText(t.s, style.Of(style.Font(t.family), style.FontSize(f32(sceneTiers[i])), style.FontWeight(sceneWeight)), 0)
	}
	return t.lays[i], sceneTiers[i]
}

// word draws t size big, its middle at (x, y), turned by rot and scaled
// by k more.
func (g *sceneG) word(t *sceneText, size, x, y, rot, k float64, c style.Color) {
	g.wordXY(t, size, x, y, rot, k, k, c)
}

func (g *sceneG) wordXY(t *sceneText, size, x, y, rot, kx, ky float64, c style.Color) {
	panicStub()
}

// A sceneItem is a word, or in a column a character, as a shot lays it
// out: its middle, size and width, about the middle of the shot.
type sceneItem struct {
	t            *sceneText
	wi           int
	cx, cy, size float64
	w            float64
	rot          float64 // its own lean, in the layout's frame
	hero         bool
}

// sceneMess is how far each group's words are let out of line: the
// paper sets pasted up, the geometric ones kept nearly ruled.
var sceneMess = [4]float64{0.6, 1.4, 0.35, 1}

// mess is how far set k's words leave their line at the plan's
// amplitude: little when calm, nearly twice when chaotic.
func (p *scenePlan) mess(k int) float64 {
	m := 0.6
	for gi, sets := range sceneGroups {
		if slices.Contains(sets[:], k) {
			m = sceneMess[gi]
		}
	}
	a := p.amp
	if a == 0 {
		a = 1
	}
	if a < 1 {
		return m * (1 - (1-a)/0.35*0.75)
	}
	return m * (1 + (a-1)/0.35*0.8)
}

// sceneRows cuts ws into n rows of about as many characters, none empty.
func sceneRows[T any](ws []T, n int, chars func(T) int) [][]T {
	n = min(n, len(ws))
	total := 0
	for _, w := range ws {
		total += chars(w)
	}
	var rows [][]T
	from, acc := 0, 0
	for i, w := range ws {
		acc += chars(w)
		left := len(ws) - i - 1
		if len(rows) < n-1 && (acc*n >= total*(len(rows)+1) || left == n-1-len(rows)) && left > 0 {
			rows = append(rows, ws[from:i+1])
			from = i + 1
		}
	}
	return append(rows, ws[from:])
}

type sceneLayout struct {
	items          []sceneItem
	rot, f         float64
	cx, cy         float64 // where its middle is on the stage
	column         bool
	x0, y0, x1, y1 float64 // its bounds about its middle
}

func (l *sceneLayout) bw() float64  { return l.x1 - l.x0 }
func (l *sceneLayout) bh() float64  { return l.y1 - l.y0 }
func (l *sceneLayout) bcx() float64 { return (l.x0 + l.x1) / 2 }
func (l *sceneLayout) bcy() float64 { return (l.y0 + l.y1) / 2 }

// frame is the layout's own frame, f moved along a shot's flow first.
func (l *sceneLayout) frame() sim { return sim{x: l.cx, y: l.cy, r: l.rot, s: 1} }

// layout lays shot s out on set k.
func (g *sceneG) layout(s *sceneShot, k int) *sceneLayout {
	if l := s.lays[k]; l != nil {
		return l
	}
	W, H := g.W, g.H
	mode := sceneModes[k][s.idx%3]
	if !s.cjk && mode == modeColumn {
		mode = modeTilt
	}
	heroK := 1.8
	if k == setStrands {
		heroK = 1.6
	}
	f0 := min(W*0.068, H*0.15)
	if s.cjk {
		f0 = min(W*0.08, H*0.15)
	}
	rel := func(i int) float64 {
		switch {
		case i == s.hero:
			return heroK
		case s.words[i].part:
			return 0.7
		}
		return 1
	}
	L := &sceneLayout{f: f0}
	if mode == modeColumn {
		type ch struct {
			t  *sceneText
			wi int
			r  float64
		}
		var chars []ch
		for i, w := range s.words {
			for _, r := range w.text {
				if !unicode.IsSpace(r) {
					chars = append(chars, ch{g.plan.text(string(r)), i, rel(i)})
				}
			}
		}
		cols := 1
		if len(chars) > 6 {
			cols = 2
		}
		per := (len(chars) + cols - 1) / cols
		colH := func(a []ch) float64 {
			h := 0.0
			for _, c := range a {
				h += c.r * f0 * 1.04
			}
			return h
		}
		var cs [][]ch
		tallest := 0.0
		for c := range cols {
			a := chars[min(c*per, len(chars)):min((c+1)*per, len(chars))]
			cs = append(cs, a)
			tallest = max(tallest, colH(a))
		}
		sc := min(1, H*0.74/max(tallest, 1))
		f := f0 * sc
		L.f = f
		for c, a := range cs {
			x := 0.0
			if cols > 1 {
				x = f * 1.05
				if c == 1 {
					x = -f * 1.05
				}
			}
			y := -colH(a) * sc / 2
			if c == 1 {
				y += f * 0.9
			}
			if cols == 2 {
				y -= f * 0.45
			}
			for _, ch := range a {
				sz := ch.r * f
				L.items = append(L.items, sceneItem{t: ch.t, wi: ch.wi, cx: x, cy: y + sz*0.52, size: sz, w: sz, hero: ch.wi == s.hero})
				y += sz * 1.04
			}
		}
		L.column = true
	} else {
		type wd struct {
			t        *sceneText
			wi       int
			size, tw float64
			adv      float64
		}
		mess := g.plan.mess(k)
		ws := make([]wd, len(s.words))
		for i, w := range s.words {
			t := g.plan.text(w.text)
			size := rel(i) * f0
			if i != s.hero {
				// Pasted up, the words are cut from type of a few sizes.
				size *= 1 + (rnd(s.seed, 300+float64(i))-0.5)*0.22*min(mess, 1.5)
			}
			tw := t.w * size / sceneRef
			adv := tw
			if w.space {
				adv += size * 0.3
			}
			ws[i] = wd{t, i, size, tw, adv}
		}
		n := 1
		switch {
		case mode == modeStack:
			n = 2
		case mess >= 0.9 && len(ws) >= 5:
			// A long line, loose enough, breaks into ragged rows.
			n = 2
			if len(ws) >= 8 && mess >= 1.2 {
				n = 3
			}
		}
		rows := sceneRows(ws, n, func(w wd) int { return len([]rune(s.words[w.wi].text)) })
		rowW := func(r []wd) float64 {
			w := 0.0
			for _, x := range r {
				w += x.adv
			}
			return w
		}
		maxW := W * 0.84
		switch {
		case k == setProgress:
			maxW = W * 0.56
		case mode == modeTilt:
			maxW = W * 0.78
		}
		widest := 0.0
		for _, r := range rows {
			widest = max(widest, rowW(r))
		}
		sc := min(1, maxW/max(widest, 1))
		L.f = f0 * sc
		rowH := make([]float64, len(rows))
		// Rows set out of line need room between them not to run into
		// each other.
		gap := f0 * sc * 0.14 * mess
		totH := gap * float64(len(rows)-1)
		for ri, r := range rows {
			for _, x := range r {
				rowH[ri] = max(rowH[ri], x.size*sc*1.02)
			}
			totH += rowH[ri]
		}
		top := -totH / 2
		for ri, r := range rows {
			fr := float64(ri)
			// Rows step out to either side, each off by a little more, and
			// lean their own way; in them each word leans and sits a little
			// off the line, so a line reads as pasted up, not typed.
			shift := (rnd(s.seed, 120+fr) - 0.5) * W * 0.06 * mess
			if len(rows) > 1 {
				shift += W * 0.05 * (fr*2/float64(len(rows)-1) - 1)
			}
			rr := (rnd(s.seed, 130+fr) - 0.5) * 0.06 * mess
			x := -rowW(r)*sc/2 + shift
			base := top + rowH[ri]*0.86
			rcx, rcy := shift, top+rowH[ri]/2
			c, sn := math.Cos(rr), math.Sin(rr)
			for _, w := range r {
				size, tw := w.size*sc, w.tw*sc
				fw := float64(w.wi)
				wr := (rnd(s.seed, 140+fw) - 0.5) * 0.07 * mess
				if w.wi == s.hero {
					wr *= 0.5
				}
				dx, dy := x+tw/2-rcx, base-size*0.35+(rnd(s.seed, 160+fw)-0.5)*size*0.1*mess-rcy
				L.items = append(L.items, sceneItem{t: w.t, wi: w.wi, cx: rcx + dx*c - dy*sn, cy: rcy + dx*sn + dy*c,
					size: size, w: tw, rot: rr + wr, hero: w.wi == s.hero})
				x += w.adv * sc
			}
			top += rowH[ri] + gap
		}
		if mode == modeTilt {
			L.rot = s.lean * (0.13 + rnd(s.seed, 42)*0.1)
			if k == setStrands {
				L.rot = s.lean * (0.08 + rnd(s.seed, 42)*0.08)
			}
		}
	}
	ox, oy := rnd(s.seed, 3)-0.5, rnd(s.seed, 4)-0.5
	L.cx = W/2 + ox*W*0.08
	switch k {
	case setProgress:
		L.cx = W * 0.6
	case setStrands:
		side := 1.0
		if s.idx%2 == 1 {
			side = -1
		}
		k := 0.3
		if L.column {
			k = 1
		}
		L.cx = W/2 + side*W*0.12*k
	}
	L.cy = H * 0.5
	switch k {
	case setFull:
		L.cy = H * 0.47
	case setWindow, setGrid:
		L.cy = H * 0.4
	case setSky:
		L.cy = H * 0.45
	}
	L.cy += oy * H * 0.06
	L.x0, L.y0, L.x1, L.y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, it := range L.items {
		x0, y0, x1, y1 := it.cx-it.w/2, it.cy-it.size*0.51, it.cx+it.w/2, it.cy+it.size*0.49
		if L.column {
			x0, y0, x1, y1 = it.cx-it.size/2, it.cy-it.size/2, it.cx+it.size/2, it.cy+it.size/2
		}
		L.x0, L.y0, L.x1, L.y1 = min(L.x0, x0), min(L.y0, y0), max(L.x1, x1), max(L.y1, y1)
	}
	if len(L.items) == 0 {
		L.x0, L.y0, L.x1, L.y1 = 0, 0, 0, 0
	}
	s.lays[k] = L
	return L
}

// heroBox is where the main word is in L's frame.
func (l *sceneLayout) heroBox() (x, y, w, h float64, ok bool) {
	x0, x1, size, cy := math.Inf(1), math.Inf(-1), 0.0, 0.0
	for _, it := range l.items {
		if !it.hero {
			continue
		}
		if l.column {
			return it.cx - it.size*0.56, it.cy - it.size*0.56, it.size * 1.12, it.size * 1.12, true
		}
		x0, x1, size, cy = min(x0, it.cx-it.w/2), max(x1, it.cx+it.w/2), it.size, it.cy
		ok = true
	}
	return x0 - size*0.08, cy - size*0.51, x1 - x0 + size*0.16, size * 1.04, ok
}

// The curves of the shots' moves.
func eoc(t float64) float64 { return 1 - math.Pow(1-clamp(t, 0, 1), 3) }

func eio(t float64) float64 {
	t = clamp(t, 0, 1)
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

func backOut(t float64) float64 {
	t = clamp(t, 0, 1) - 1
	return 1 + 2.4*t*t*t + 1.4*t*t
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }

// rnd is a number from 0 to 1 that seed and o pick, the same each time.
func rnd(seed, o float64) float64 {
	v := math.Sin(seed*12.9898+o*78.233) * 43758.5453
	return v - math.Floor(v)
}

// heroPop is the main word landing: big, held a moment, then a little
// bounce.
func heroPop(u float64) float64 {
	switch {
	case u < 0:
		return 1
	case u < 0.07:
		return mix(1.35, 1, eoc(u/0.07))
	case u < 0.13:
		return 1
	}
	return 1 + 0.09*math.Exp(-(u-0.13)*9)*math.Sin((u-0.13)*22)
}

// spread is how far the words sung have drawn apart, up to 5.5 % by the
// end of the shot.
func (g *sceneG) spread(w *sceneWord, s *sceneShot) float64 {
	if g.still {
		return 0
	}
	rs := max(w.end, w.start+0.3)
	return 0.055 * g.amp() * eio((g.t-rs)/max(s.next-rs, 0.3))
}

// sceneGlyphs are the characters words scramble through.
const sceneGlyphs = "夜光风灯心纸星路网信天回望寄写缠话放走群慢满落色"

func scrambled(text string, seed, t float64) string {
	n := math.Floor(t * 9)
	glyphs := []rune(sceneGlyphs)
	var b strings.Builder
	for i, c := range text {
		r := rnd(n+seed*3, float64(i))
		switch {
		case unicode.Is(unicode.Han, c):
			b.WriteRune(glyphs[int(r*float64(len(glyphs)))%len(glyphs)])
		case c >= 'a' && c <= 'z':
			b.WriteRune('a' + rune(r*26))
		case c >= 'A' && c <= 'Z':
			b.WriteRune('A' + rune(r*26))
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// drawLine draws the words of shot s laid out as L on set k: col before
// they are sung, heroCol for the main word sung, acc the accents of the
// entries. par is how far the shot has moved, for the near words to move
// more.
func (g *sceneG) drawLine(s *sceneShot, L *sceneLayout, k int, col, heroCol, acc style.Color, par [2]float64) {
	panicStub()
}

// sceneSetOf is the set shot s is drawn on.
func sceneSetOf(g *sceneG, s *sceneShot) int { return g.setOf(s.sec) }

// heroFrame frames shot s's main word as it lands: a box, or corner
// brackets.
func (g *sceneG) heroFrame(k int, s *sceneShot, brackets bool, c style.Color, par [2]float64) {
	panicStub()
}

// shotState is the shot of section si now, and the one before it while
// it is still leaving.
func (g *sceneG) shotState(si int) (cur, last, prev *sceneShot) {
	shots := g.plan.secs[si].shots
	ci := 0
	for i, s := range shots {
		if s.at <= g.t {
			ci = i
		}
	}
	cur = shots[ci]
	if ci > 0 {
		last = shots[ci-1]
		if g.t < cur.at+last.hd {
			prev = last
		}
	}
	return cur, last, prev
}

// A shotXf is where a shot is as it comes in and leaves along its flow.
type shotXf struct{ x, y, sc, a, creep float64 }

func (g *sceneG) shotXf(s *sceneShot) shotXf {
	t := g.t
	ex := 0.0
	if s.hasNext {
		ex = eio((t - s.next) / s.hd)
	}
	if g.off {
		if s.hasNext && t >= s.next {
			return shotXf{sc: 1}
		}
		return shotXf{sc: 1, a: 1}
	}
	if g.still {
		in := 1.0
		if !s.bridge {
			in = eio((t - s.at) / 0.4)
		}
		return shotXf{sc: 1, a: (1 - ex) * in}
	}
	span := math.Abs(math.Cos(s.flow))*g.W + math.Abs(math.Sin(s.flow))*g.H
	pr := clamp((t-s.at)/max(s.next-s.at, 0.2), 0, 1)
	en := 1.0
	if !s.bridge {
		en = eoc((t - s.at) / (s.hd * 0.8))
	}
	tr := ex*span*0.55 - (1-en)*span*0.32
	return shotXf{x: math.Cos(s.flow) * tr, y: math.Sin(s.flow) * tr, sc: 1 - ex*0.08, a: 1 - ex, creep: eio(pr) * span * 0.035}
}

// pace is how long shot s's words take.
func pace(s *sceneShot) float64 {
	end := s.next
	if n := len(s.words); n > 0 {
		end = s.words[n-1].end
	}
	return max(0.5, end-s.t0)
}

// stag is how far a part of shot s's composition has come in: one that
// starts df and takes sf of the shot's pace, done as its words are.
func (g *sceneG) stag(s *sceneShot, df, sf float64) float64 {
	if g.still {
		return 1
	}
	p := pace(s)
	d, sp := clamp(p*df, 0, 1.4), clamp(p*sf, 0.7, 2.6)
	k := min(1, p/(d+sp))
	return eoc((g.t - s.t0 - d*k) / (sp * k))
}

// fl is the move of a part of shot s's composition e of the way in: from
// upstream, then creeping downstream under the words.
func (g *sceneG) fl(s *sceneShot, e float64, xf shotXf) sim {
	b := (1-e)*max(g.W, g.H)*0.09 - xf.creep
	return simT(-math.Cos(s.flow)*b, -math.Sin(s.flow)*b)
}

// A sceneCam is a shot's camera: a slow push along its flow, a breath of
// handheld once its words are in, and a punch as the main word lands.
func (g *sceneG) camera(s *sceneShot) sim {
	t, W, H := g.t, g.W, g.H
	am := 0.0
	if !g.still {
		pr := (t - s.at) / max(s.next-s.at, 0.2)
		cc := clamp(pr, 0, 1)
		am = cc*0.5 + eio(cc)*0.5 + max(0, pr-1)*0.35
	}
	tv := max(W, H) * 0.02
	fx, fy := math.Cos(s.flow), math.Sin(s.flow)
	z0 := 1 + rnd(s.seed, 14)*0.02
	push := 0.015
	if s.idx%2 == 1 {
		push = 0.035
	}
	z, r := mix(z0, z0+push, am), (rnd(s.seed, 11)-0.5)*0.014
	x, y := fx*mix(-tv/2, tv/2, am), fy*mix(-tv/2, tv/2, am)
	if !g.still {
		done := s.t0
		if n := len(s.words); n > 0 {
			done = s.words[n-1].start + 0.35
		}
		if bw := eio((t - done) / 1.2); bw > 0 {
			T, ph := t*math.Pi*2, rnd(s.seed, 15)*6.28
			x += W * 0.006 * (math.Sin(T*0.13+ph)*0.65 + math.Sin(T*0.31+ph*1.7)*0.35) * bw
			y += H * 0.006 * (math.Cos(T*0.11+ph*2.3)*0.65 + math.Sin(T*0.29+ph*0.9)*0.35) * bw
			z += 0.002 * math.Sin(T*0.09+ph*1.3) * bw
			r += 0.0015 * math.Sin(T*0.07+ph*2.9) * bw
		}
		if s.main {
			if u := t - s.words[s.hero].start; u > 0.13 {
				z += 0.025 * (1 - math.Exp(-(u-0.13)/0.03)) * math.Exp(-(u-0.13)*7) * g.beat
			}
		}
		sec := &g.plan.secs[s.sec]
		if sec.role == 2 && s == sec.first {
			if v := t - s.at; v > 0 {
				z += 0.07 * (1 - math.Exp(-v/0.04)) * math.Exp(-v*5) * g.beat
			}
		}
	}
	return simT(W/2+x, H/2+y).of(sim{r: r, s: z}).of(simT(-W/2, -H/2))
}

// A sceneComp draws a shot's composition and returns its panels.
type sceneComp func(s *sceneShot, L *sceneLayout, xf shotXf, par [2]float64) []scenePan

// A sceneLine draws a shot's words, inv in the colors of its panels.
type sceneLine func(s *sceneShot, L *sceneLayout, inv bool, par [2]float64)

// shotFrame puts a shot's camera and its move on the stage together.
func (g *sceneG) shotFrame(s *sceneShot, xf shotXf) sim {
	x, y := g.W/2, g.H/2
	return simT(x+xf.x, y+xf.y).of(sim{s: xf.sc}).of(simT(-x, -y)).of(g.camera(s))
}

// grow, while boxing, grows the box to hold the rectangle drawn here.
func (g *sceneG) grow(x, y, w, h float64) {
	if !g.boxing {
		return
	}
	for _, d := range [4][2]float64{{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h}} {
		px, py := g.at().apply(d[0], d[1])
		g.box = [4]float64{min(g.box[0], px), min(g.box[1], py), max(g.box[2], px), max(g.box[3], py)}
	}
}

// panBox is the box on the stage of r in the frame f.
func (g *sceneG) panBox(f sim, r ui.Rect) [4]float64 {
	b := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	x, y, w, h := float64(r.X), float64(r.Y), float64(r.W), float64(r.H)
	for _, d := range [4][2]float64{{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h}} {
		px, py := f.apply(d[0], d[1])
		b = [4]float64{min(b[0], px), min(b[1], py), max(b[2], px), max(b[3], py)}
	}
	return b
}

// drawShots draws the shots of section si in view: each one's
// composition, its words, and the words over its panels again in their
// colors.
func (g *sceneG) drawShots(si int, comp sceneComp, words sceneLine, ink style.Color) {
	cur, _, prev := g.shotState(si)
	k := g.setOf(si)
	for _, s := range []*sceneShot{prev, cur} {
		if s == nil {
			continue
		}
		xf := g.shotXf(s)
		if xf.a <= 0 {
			continue
		}
		g.withAlpha(xf.a, func() {
			f := g.shotFrame(s, xf)
			par := [2]float64{xf.x, xf.y}
			var L *sceneLayout
			var pans []scenePan
			var box [4]float64
			g.in(f, func() {
				if len(s.words) > 0 {
					L = g.layout(s, k)
				}
				pans = comp(s, L, xf, par)
				g.panned = len(pans) > 0
				if L != nil {
					g.withAlpha(g.lyricA, func() { box = g.boxed(func() { words(s, L, false, par) }) })
				}
			})
			defer func() { g.panned = false }()
			if L == nil {
				return
			}
			// The words again over each panel, cut to it. A turned cut is
			// drawn through a mask made again each frame it moves, as big
			// as what it holds: a straight cut to the words where they
			// cross the panel keeps it small.
			base := g.at()
			g.withAlpha(g.lyricA, func() {
				for _, p := range pans {
					inv := func() { g.in(f, func() { g.clipIn(p.f, p.r, p.radius, func() { words(s, L, true, par) }) }) }
					if base.r != 0 || base.s != 1 {
						// Inside a turned transition: as it is.
						inv()
						continue
					}
					b := g.panBox(base.of(f).of(p.f), p.r)
					x0, y0 := max(box[0], b[0], 0)-2, max(box[1], b[1], 0)-2
					x1, y1 := min(box[2], b[2], g.W)+2, min(box[3], b[3], g.H)+2
					if x1 <= x0 || y1 <= y0 {
						continue
					}
					// Where the words are all in the panel, or all out of it,
					// they need no turned cut.
					pf := base.of(f).of(p.f).inv()
					var lx, ly [4]float64
					for i, d := range [4][2]float64{{box[0], box[1]}, {box[2], box[1]}, {box[0], box[3]}, {box[2], box[3]}} {
						lx[i], ly[i] = pf.apply(d[0], d[1])
					}
					rx0, ry0 := float64(p.r.X), float64(p.r.Y)
					rx1, ry1 := rx0+float64(p.r.W), ry0+float64(p.r.H)
					if max(lx[0], lx[1], lx[2], lx[3]) <= rx0 || min(lx[0], lx[1], lx[2], lx[3]) >= rx1 ||
						max(ly[0], ly[1], ly[2], ly[3]) <= ry0 || min(ly[0], ly[1], ly[2], ly[3]) >= ry1 {
						continue
					}
					rd := p.radius
					if min(lx[0], lx[1], lx[2], lx[3]) >= rx0+rd && max(lx[0], lx[1], lx[2], lx[3]) <= rx1-rd &&
						min(ly[0], ly[1], ly[2], ly[3]) >= ry0+rd && max(ly[0], ly[1], ly[2], ly[3]) <= ry1-rd {
						inv = func() { g.in(f, func() { words(s, L, true, par) }) }
					}
					x0, y0 = math.Floor(x0)-base.x, math.Floor(y0)-base.y
					x1, y1 = math.Ceil(x1)-base.x, math.Ceil(y1)-base.y
					g.p.Clip(ui.Rect{X: f32(x0), Y: f32(y0), W: f32(x1 - x0), H: f32(y1 - y0)}, 0, inv)
				}
			})
		})
	}
	if cur.bridge && ink.A > 0 {
		g.countdown(si, ink)
	}
}

// countdown counts 3, 2, 1 into a loud section after a quieter one.
func (g *sceneG) countdown(si int, ink style.Color) {
	sec := &g.plan.secs[si]
	if sec.role != 2 || si == 0 || g.plan.secs[si-1].role == 2 || sec.first == nil || g.still {
		return
	}
	beat := 0.625
	tr := 0.3
	if g.setOf(si) != g.setOf(si-1) {
		tr = trLength[sceneTransitions[g.group][(si-1)%4]]
	}
	cb := min(beat, (sec.first.at-sec.start-tr-0.1)/3)
	if cb < 0.25 {
		return
	}
	for n := 3; n >= 1; n-- {
		u := g.t - (sec.first.at - float64(n)*cb)
		if u < 0 || u >= cb {
			continue
		}
		s := mix(1.6, 1, eoc(u/0.15))
		a := clamp((cb-u)/0.12, 0, 1) * clamp(u/0.05, 0, 1)
		g.in(sim{x: g.W / 2, y: g.H / 2, s: s}, func() {
			g.withAlpha(a, func() {
				size := g.H * 0.2
				g.word(g.plan.text(string(rune('0'+n))), size, 0, g.H*0.012, 0, 1, ink)
				g.ring(0, 0, g.H*0.16, 3, ink)
			})
		})
	}
}

// wmark draws shot s's watermark: another line's main word, huge and
// faint, drifting.
func (g *sceneG) wmark(s *sceneShot, xf shotXf, c style.Color, alpha float64) {
	if s.wm == "" {
		return
	}
	e := g.stag(s, 0.1, 0.6)
	if e <= 0 {
		return
	}
	g.in(g.fl(s, e, xf), func() {
		g.withAlpha(alpha*e, func() {
			g.word(g.plan.text(s.wm), min(g.H*0.62, g.W*0.4), g.W*(0.3+rnd(s.seed, 21)*0.4)+(g.t-s.t0)*8*g.drift(), g.H*0.5, 0, 1, c)
		})
	})
}
