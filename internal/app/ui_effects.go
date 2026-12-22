package app

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/player"
)

// The sound effects, as a pane of their own from a song's details: on the
// left the presets, each drawn as the curve it makes; on the right what
// the sound is now, the ten bands as one curve to drag, the finer
// controls, and the sound placed round the head and in a room. They shape
// every song, and are kept.

// effectsView is the pane: open or not, and whether what was changed has
// yet to be heard at once and kept.
type effectsView struct {
	open    bool
	dirty   bool
	held    bool // a slider is being dragged, this frame
	compare bool // the effects are off while 按住听原声 is held
}

// effectPreset is a starting point: the bands, and how much of the bass,
// the room, the voice and the evening out, and what it is called.
type effectPreset struct {
	id, label, desc string
	bands           [10]float64
	bass, width     float64
	vocal, loud     float64
}

// effectPresets are the presets the pane offers, the first leaving the
// sound as it is.
var effectPresets = []effectPreset{
	{"flat", "原声", "不做处理，保留录音原貌", [10]float64{}, 0, 0, 0, 0},
	{"pop", "流行", "人声靠前，节奏明快", [10]float64{-1, 0, 1.5, 3, 3.5, 2.5, 1, 0, 1, 1.5}, 0.15, 0.1, 0.2, 0},
	{"rock", "摇滚", "鼓点有力，吉他明亮", [10]float64{4, 3, 2, 0, -1.5, -1, 1, 2.5, 3.5, 4}, 0.2, 0.15, 0, 0},
	{"jazz", "爵士", "温暖松弛，像在小酒馆", [10]float64{3, 2, 1, 2, -1, -1, 0, 1, 2, 3}, 0, 0.2, 0, 0},
	{"classical", "古典", "层次开阔，弦乐通透", [10]float64{4, 3, 2, 1, -1, -1, 0, 2, 3, 4}, 0, 0.3, 0, 0},
	{"electronic", "电子", "低频饱满，高频闪亮", [10]float64{4, 3.5, 1, 0, -2, 1.5, 1, 1, 3, 4}, 0.35, 0.25, 0, 0},
	{"vocal", "人声", "突出歌声，听清每个字", [10]float64{-2, -2, -1, 1, 3, 4, 3.5, 1.5, 0, -1}, 0, 0, 0.6, 0},
	{"bass", "重低音", "低频下潜，鼓点更震撼", [10]float64{6, 5, 4, 2, 0, 0, 0, 0, 0, 0}, 0.5, 0, 0, 0},
	{"night", "夜间", "高音柔和，音量平稳不吵人", [10]float64{0, 0, 0, 0, 0, 0, -1, -2, -3.5, -5}, 0, 0, 0, 0.6},
}

// customPreset is what the effects are once the listener shaped them.
const customPreset = "custom"

// iconHeadphones is the icon of 按住听原声.
var iconHeadphones = strokeIcon(`<path d="M4 15v-3a8 8 0 0 1 16 0v3"/><path d="M4 15h3v5H5a1 1 0 0 1-1-1z"/><path d="M20 15h-3v5h2a1 1 0 0 0 1-1z"/>`)

func (a *app) openEffects() {
	a.effects.open = true
	a.redraw()
}

// effectsChanged has what plays shaped as the settings say: heard at once
// once no slider is held, rather than after the second decoded ahead, and
// kept then.
func (a *app) effectsChanged() {
	a.pl.SetEffects(a.currentEffects(), false)
	a.effects.dirty = true
}

// effectsSettle hears and keeps what changed, once nothing is held.
func (a *app) effectsSettle() {
	if !a.effects.dirty || a.effects.held {
		return
	}
	a.effects.dirty = false
	a.pl.SetEffects(a.currentEffects(), true)
	a.settings.save()
}

// usePreset starts from p, turning the effects on.
func (a *app) usePreset(p effectPreset) {
	e := &a.settings.Effects
	e.On, e.Bands, e.Bass, e.Width, e.Vocal, e.Loudness = true, p.bands, p.bass, p.width, p.vocal, p.loud
	a.settings.EffectsPreset = p.id
	a.effectsChanged()
}

// shaped marks the effects the listener's own, turned on, as the curve or
// a finer control moved.
func (a *app) shaped() {
	a.settings.Effects.On = true
	a.settings.EffectsPreset = customPreset
	a.effectsChanged()
}

// presetLabel names the preset the effects are at.
func (a *app) presetLabel() string {
	for _, p := range effectPresets {
		if p.id == a.settings.EffectsPreset {
			return p.label
		}
	}
	switch a.settings.EffectsPreset {
	case customPreset:
		return "自定义"
	case smartPreset:
		return "智能音效"
	case moodPreset:
		return "情绪调音"
	}
	return effectPresets[0].label
}

// presetDesc says in a line what the preset the effects are at does: for
// those that choose themselves, what they chose for this song.
func (a *app) presetDesc() string {
	e := a.settings.Effects
	switch {
	case !e.On:
		return "音效已关闭，选一个预设就会打开"
	case a.effects.compare:
		return "正在听原声，松开恢复"
	}
	for _, p := range effectPresets {
		if p.id == a.settings.EffectsPreset {
			return p.desc
		}
	}
	switch a.settings.EffectsPreset {
	case smartPreset:
		if a.auto.note != "" {
			return a.auto.note + " · 每首歌自动挑选，切歌时平滑过渡"
		}
		return "按音源的曲风，每首歌自动挑选最合适的预设"
	case moodPreset:
		if a.auto.note != "" {
			return a.auto.note
		}
		return "读取歌曲的情绪标签和歌词，按情绪调音"
	}
	return "拖动曲线上的点调整，双击归零"
}

// effectsFollowAuto shows, while the effects choose themselves, what they
// chose: the curve and the finer controls are where the song's are, so
// that moving one goes on from there.
func (a *app) effectsFollowAuto() {
	if a.effects.held || !a.autoOn() || a.auto.fx == nil {
		return
	}
	e, fx := &a.settings.Effects, a.auto.fx
	e.Bands, e.Bass, e.Treble, e.Width, e.Depth, e.Vocal, e.Loudness = fx.Bands, fx.Bass, fx.Treble, fx.Width, fx.Depth, fx.Vocal, fx.Loudness
}

// effectsDialog is the pane of the effects: the presets down the left, and
// on the right the curve, the finer controls, the space and the room.
func (a *app) effectsDialog() {
	panicStub()
}

// effectsCompare turns the effects off while 按住听原声 is held, and back
// as it lets go, heard at once either way.
func (a *app) effectsCompare(held bool) {
	if a.effects.compare == held {
		return
	}
	a.effects.compare = held
	fx := a.currentEffects()
	if held {
		fx.On = false
	}
	a.pl.SetEffects(fx, true)
	a.redraw()
}

// railHeading is a group's name in the presets' rail.
func railHeading(ink paneInk, title string, top float32) {
	// TODO(mygo 1.0): .TextColor(ink.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(title).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(ink.faint), style.Margin(top, 0, 6, 10))
}

// effectsRail is the presets down the left: those that choose themselves,
// those of a kind of music, each drawn as its curve, and the listener's own.
func (a *app) effectsRail(ink paneInk) {
	id := a.settings.EffectsPreset
	ui.Column().Key("fx-rail").Style(style.Width(176), style.NoShrink(true), style.Gap(2)).Children(func() {
		railHeading(ink, "自动", 2)
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, m := range []struct {
			id, label string
			icon      *ui.SVG
		}{{smartPreset, "智能音效", iconWand}, {moodPreset, "情绪调音", iconHeart}} {
			icon := m.icon
			if a.railItem("auto-"+m.id, m.label, id == m.id, func(col style.Color) {
				ui.Box().Style(style.Width(30), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ui.Icon(icon).Style(style.Width(15), style.Height(15), style.TextColor(col))
				})
			}) {
				a.useAuto(m.id)
			}
		}
		railHeading(ink, "风格", 14)
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range effectPresets {
			p := &effectPresets[i]
			if a.railItem("preset-"+p.id, p.label, id == p.id, func(col style.Color) {
				bands := p.bands
				ui.Box().Style(style.Width(30), style.Height(16), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) { drawShape(pt, r, bands, col) })
			}) {
				a.usePreset(*p)
			}
		}
		// TODO(mygo 1.0): .Background(ink.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Height(1), style.Background(ink.line), style.Margin(8, 10, 8, 10))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.railItem("preset-custom", "自定义", id == customPreset, func(col style.Color) {
			ui.Box().Style(style.Width(30), style.Height(16), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { drawFaders(p, r, col) })
		}) && id != customPreset {
			// From where the sound is now.
			a.shaped()
		}
	})
}

// railItem is a preset in the rail: its glyph and its name, on a quiet fill
// while it is chosen, the glyph in the accent while the effects are on. It
// reports a click.
func (a *app) railItem(key, label string, chosen bool, glyph func(col style.Color)) bool {
	panicStub()
	var r0 bool
	return r0
}

// effectsNow is what the effects are at: the preset's name, what it does,
// and 按住听原声.
func (a *app) effectsNow(ink paneInk) {
	panicStub()
}

// eqHeight is how tall the equalizer's bands run.
const eqHeight = 128

// knobEQ is the size of a band's point on the curve.
const knobEQ = 10

// equalizer is the ten bands as one curve, filled to the zero line, a
// point on it for each band to drag up or down. A preset chosen, the curve
// glides to its shape; held to hear the sound as it was, it lies flat.
func (a *app) equalizer(ink paneInk) {
	panicStub()
}

// curveThrough adds to path, which is at pts[0], a curve through the rest
// of pts, as smooth as Catmull-Rom makes it.
func curveThrough(path *ui.Path, pts []ui.Point) *ui.Path {
	for i := 0; i+1 < len(pts); i++ {
		p0, p1, p2, p3 := pts[max(i-1, 0)], pts[i], pts[i+1], pts[min(i+2, len(pts)-1)]
		path.CubeTo(p1.X+(p2.X-p0.X)/6, p1.Y+(p2.Y-p0.Y)/6, p2.X-(p3.X-p1.X)/6, p2.Y-(p3.Y-p1.Y)/6, p2.X, p2.Y)
	}
	return path
}

// drawShape draws bands small in r, a preset's glyph: its curve, ±7 dB
// to the edges.
func drawShape(p *ui.Painter, r ui.Rect, bands [10]float64, col style.Color) {
	pts := make([]ui.Point, len(bands))
	for i, g := range bands {
		g = max(-7, min(7, g))
		pts[i] = ui.Point{X: r.X + 1 + (r.W-2)*float32(i)/float32(len(bands)-1), Y: r.Y + r.H/2 - float32(g/7)*(r.H/2-1.5)}
	}
	p.StrokePath(curveThrough((&ui.Path{}).MoveTo(pts[0].X, pts[0].Y), pts), 1.5, col)
}

// drawFaders draws three faders small in r, the glyph of 自定义.
func drawFaders(p *ui.Painter, r ui.Rect, col style.Color) {
	for i, at := range []float32{0.35, 0.7, 0.5} {
		x := r.X + r.W*(0.25+0.25*float32(i))
		p.Fill(ui.Rect{X: x - 0.75, Y: r.Y + 1, W: 1.5, H: r.H - 2}, col.Alpha(0.55), 0.75)
		y := r.Y + 1 + (r.H-2)*(1-at)
		p.Fill(ui.Rect{X: x - 3, Y: y - 1.5, W: 6, H: 3}, col, 1.5)
	}
}

// bandSlider is band i, standing up over the curve: up lifts it, down
// cuts it. It shows its point on the curve at g, where the curve is drawn
// now, and its gain above while it is pointed at or held.
func (a *app) bandSlider(i int, g float32, color style.Color, ink paneInk) {
	panicStub()
}

// fineControls are the finer controls: what each moves, its name, what it
// does, and whether it goes down as well as up.
var fineControls = []struct {
	key, label, tip string
	lo              float64
}{
	{"bass", "低音", "低音：向左减弱，向右加强", -1},
	{"treble", "高音", "高音：向左减弱，向右加强", -1},
	{"vocal", "人声", "人声增强：居中的人声更靠前、更清楚，伴奏不受影响", 0},
	{"loud", "响度", "响度均衡：压低过响的段落、抬起轻柔的段落", 0},
	{"depth", "纵深", "环绕深度：声音前后的层次", 0},
	{"width", "声场", "声场宽度：左右声场更开阔", 0},
}

// fineValue is where the finer control of key is.
func fineValue(e *player.Effects, key string) *float64 {
	switch key {
	case "bass":
		return &e.Bass
	case "treble":
		return &e.Treble
	case "vocal":
		return &e.Vocal
	case "loud":
		return &e.Loudness
	case "depth":
		return &e.Depth
	}
	return &e.Width
}

// effectsFine is the finer controls, two by two, and 重置 while any is
// moved.
func (a *app) effectsFine(ink paneInk) {
	panicStub()
}

// effectsSpace is the sound placed round the head, how fast it goes round
// in 8D, and the room it plays in: these go with any preset.
func (a *app) effectsSpace(ink paneInk) {
	panicStub()
}

// useAuto has the effects choose themselves for each song, by id: by
// genre, or by mood.
func (a *app) useAuto(id string) {
	a.settings.Effects.On = true
	a.settings.EffectsPreset = id
	a.auto.song, a.auto.fx, a.auto.note = music.TrackKey{}, nil, ""
	a.autoFollow()
	a.effectsChanged()
}

// effectSlider is the slider of an effect, from lo, -1 or 0, to 1, and how
// much beside it, or note if one is given: one that goes down and up fills
// from its middle, and a double click puts it back to 0. It is width wide,
// or as wide as there is room for at 0; changed is called as it moves.
func (a *app) effectSlider(label string, v *float64, lo float64, width float32, note string, changed func()) {
	panicStub()
}

// effectAmount says how much of an effect from lo there is: 0, 40%, +15%.
func effectAmount(v, lo float64) string {
	n := int(math.Round(math.Abs(v) * 100))
	switch {
	case n == 0:
		return "0"
	case lo >= 0:
		return strconv.Itoa(n) + "%"
	case v > 0:
		return "+" + strconv.Itoa(n) + "%"
	}
	return "−" + strconv.Itoa(n) + "%"
}

// gainLabel says a band's gain: +3, -2.5, 0.
func gainLabel(g float64) string {
	switch {
	case g == 0:
		return "0"
	case g == float64(int(g)):
		return fmt.Sprintf("%+d", int(g))
	}
	return fmt.Sprintf("%+.1f", g)
}

// freqLabel says a band's frequency: 31, 1k, 16k.
func freqLabel(f float64) string {
	if f >= 1000 {
		return strconv.Itoa(int(f/1000)) + "k"
	}
	return strconv.Itoa(int(f))
}

// effectsNote is what the menu says of the effects beside their name.
func (a *app) effectsNote() string {
	if !a.settings.Effects.On {
		return "关闭"
	}
	return a.presetLabel()
}
