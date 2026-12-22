package app

import (
	"math"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The settings are sorted by where a setting shows, not by how it is
// made: what Now Playing looks like is one page, whatever of it is the
// backdrop, the lyrics or a glow. What is chosen by its look is chosen
// from cards showing it; the rest are rows, which say in a few words
// only what their names don't.

// choiceCards are cards to choose one of, perRow to a row, each a
// picture thumb builds over its label, with nothing about it but, on
// the one chosen, a ring: chosen is the one chosen now, or none of them
// for -1. It returns the one picked, if one was.
func (a *app) choiceCards(key, what string, labels []string, chosen, perRow int, thumb func(i int)) (int, bool) {
	panicStub()
	var r0 int
	var r1 bool
	return r0, r1
}

// settingSwitch is the switch of the settings: larger than the theme's,
// its knob springing across.
func settingSwitch(on *bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// switchStretch is how much wider a switch's knob is while it is held.
const switchStretch = 6

// switchKnob is the knob of a switch in r, inset by in, pos of the way
// across, stretched wider by stretch: from the left while it is off, toward
// the right, and from the right while it is on, its far side where it was.
func switchKnob(r ui.Rect, in, pos, stretch float32) ui.Rect {
	d := r.H - 2*in
	return ui.Rect{X: r.X + in + pos*(r.W-r.H-stretch), Y: r.Y + in, W: d + stretch, H: d}
}

// thumbHeight is how tall the cards' pictures are.
const thumbHeight = 58

// sceneThumb is the picture of a backdrop on its card: painted once for
// a cover's color, by the scene's own shaders, into a small canvas.
type sceneThumb struct {
	canvas *ui.Canvas
	tint   mygostyle.Color
	done   bool
}

// thumbTint is the color the cards' pictures are painted in: that of
// the cover Now Playing last showed, or the accent before any.
func (a *app) thumbTint() mygostyle.Color {
	if t := a.backdropCache.cover; t.A > 0 {
		return t
	}
	return a.pal.accent
}

// sceneThumbnail is the picture of the backdrop of id on its card, the
// still one for still.
func (a *app) sceneThumbnail(id string, still bool) {
	key := "scene-" + id
	if still {
		key = "still"
	}
	sv := &a.settingsView
	if sv.thumbs == nil {
		sv.thumbs = map[string]*sceneThumb{}
	}
	th := sv.thumbs[key]
	if th == nil {
		th = &sceneThumb{}
		sv.thumbs[key] = th
	}
	tint := a.settings.tintOf(id, a.thumbTint())
	box := ui.Box().Key(key).Style(mygostyle.Height(thumbHeight), mygostyle.Radius(8), mygostyle.Background(white.Alpha(0.06)))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		w, h := 176, 96
		if backdropSceneOf(id).latent && !still {
			// Its grain keeps its size in pixels, coarse on so small a
			// picture: painted larger, it shows as fine as on Now Playing.
			w, h = 3*w, 3*h
		}
		if th.canvas == nil {
			th.canvas = ui.NewCanvas(w, h)
		}
		if th.done && th.tint == tint {
			return
		}
		th.canvas.Draw(p, func(cp *ui.Painter) {
			b := ui.Rect{W: float32(w), H: float32(h)}
			if still {
				drawBackdrop(cp, b, nil, tint)
				return
			}
			// A moment of it with the music loud enough to show.
			drawScene(cp, b, id, tint, 6.4, 0.4)
			drawSceneOver(cp, b, id, tint, 6.4, 0.4, 1, nil, nil)
		})
		th.done, th.tint = true, tint
		// The canvas shows from the next frame on.
		p.AnimationFrame()
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if th.done {
		box.Children(func() {
			ui.Image(th.canvas.Bitmap()).Fit(ui.Cover).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(0), mygostyle.Radius(8))
		})
	}
}

// backdropCards choose Now Playing's backdrop: the still one, or a
// scene of the living one.
func (a *app) backdropCards() {
	s := &a.settings
	labels := []string{"静态"}
	chosen := 0
	for i, sc := range backdropScenes {
		labels = append(labels, sc.label)
		if s.Fog && backdropSceneOf(s.FogStyle) == &backdropScenes[i] {
			chosen = i + 1
		}
	}
	picked, ok := a.choiceCards("backdrop-cards", "播放页背景", labels, chosen, 5, func(i int) {
		if i == 0 {
			a.sceneThumbnail("", true)
			return
		}
		a.sceneThumbnail(backdropScenes[i-1].id, false)
	})
	if !ok {
		return
	}
	s.Fog = picked > 0
	if picked > 0 {
		s.FogStyle = backdropScenes[picked-1].id
		// One of the effects that cost power, turned on, leaves the saver.
		a.leavePowerSaver()
	}
	a.changed()
}

func (a *app) settingsNowPlayingPage(k *settingsKit) {
	panicStub()
}

// The materials the window is made of, as presets of the five switches
// under 自定义: flat color, the cover's colors with a glass bar and glass
// panels, as the app comes, or liquid glass all through.
const (
	materialFlat = iota
	materialCover
	materialGlass
)

// material returns the preset the settings are at, or -1 for a mix of
// its own.
func (s *settings) material() int {
	switch {
	case s.GlobalGlass:
		return materialGlass
	case s.SidebarGlass && s.MainGlass && s.LiquidGlass && s.GlassPanels && !s.MenuPlain && !s.DialogPlain && !s.AnalysisPlain:
		return materialCover
	case !s.SidebarGlass && !s.MainGlass && !s.LiquidGlass && !s.GlassPanels:
		return materialFlat
	}
	return -1
}

// materialNames are the presets, as they are called.
var materialNames = []string{"纯色", "封面色", "液态玻璃"}

// materialRow chooses the window's material, a preset; 自定义 sets each part
// of it (materialGroup).
func (a *app) materialRow(k *settingsKit) {
	panicStub()
}

// chooseMaterial makes the window of the preset picked.
func (a *app) chooseMaterial(picked int) {
	s, sv := &a.settings, &a.settingsView
	switch picked {
	case materialGlass:
		// Asked first, as its switch asks.
		sv.confirmGlass = true
		return
	case materialFlat:
		s.GlobalGlass, s.SidebarGlass, s.MainGlass, s.LiquidGlass, s.GlassPanels = false, false, false, false, false
		s.MenuPlain, s.DialogPlain, s.AnalysisPlain = false, false, false
	case materialCover:
		s.GlobalGlass, s.SidebarGlass, s.MainGlass, s.LiquidGlass, s.GlassPanels = false, true, true, true, true
		s.MenuPlain, s.DialogPlain, s.AnalysisPlain = false, false, false
		a.leavePowerSaver()
		if a.chosenAccent() != "" {
			a.toast = "已改用封面色背景，所选主题色将不再显示"
		}
	}
	a.changed()
}

// backgroundGroup is what lies behind the window's pages.
func (a *app) backgroundGroup(k *settingsKit) {
	k.group("背景", func() {
		a.pageImageRows(k)
		k.row("封面上的顶部遮罩", "在有封面的页面顶部铺一层淡淡的底色，让右上角的最小化、关闭按钮看得更清楚", func() {
			k.toggle("top-veil", "封面上的顶部遮罩", &a.settings.TopVeil, false, nil)
		})
	})
}

// materialParts sets each part of the window's material, in a drawer under
// its presets (materialRow).
func (a *app) materialParts(k *settingsKit) {
	panicStub()
}

func (a *app) settingsAppearancePage(k *settingsKit) {
	panicStub()
}

// opens is a row, label over desc, that opens what is under it, as the
// calendar's contents: all of it a button called name, its chevron at the
// end turning down as it opens. toggle opens or closes it.
func (k *settingsKit) opens(key, name, label, desc string, open bool, toggle func()) {
	panicStub()
}

// rowOpening is a settings row, a button if it opens what is under it,
// lit as the pointer is over it, and more as it is pressed.
func (k *settingsKit) rowOpening(o *rowOpens) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// rowLit paints the light of the row of o, inset from the card's edges.
func rowLit(p *ui.Painter, b ui.Rect, o *rowOpens) {
	if o != nil && o.lit.A > 0 {
		p.Fill(ui.Rect{X: b.X + 6, Y: b.Y + 3, W: b.W - 12, H: b.H - 6}, o.lit, 14)
	}
}

// npPreview is Now Playing in small, at the head of its settings: its
// backdrop, alive, and a few lines of lyrics set as the settings say.
type npPreview struct {
	canvas *ui.Canvas
	start  time.Time
	at     time.Time
	w, h   int
	shown  previewBackdrop
	// top is where the preview stands in the page, from the top of the
	// page's view when it is scrolled to the start, once it has been laid
	// out (placed): scrolled past it, the preview stays at the view's top
	// (previewPinned).
	top    float32
	placed bool
}

type previewBackdrop struct {
	style       string
	tint        mygostyle.Color
	fog, moving bool
	tune        latentTune // 隐现 as set out, which it shows as it changes
}

// previewDrops are drops as music lets them fall, one after another,
// for a picture that moves, at drift seconds.
func previewDrops(drift float32) []float32 {
	const every = 3.4
	out := make([]float32, 4*sceneDrops)
	for i := range 4 {
		phase := float32(i) * every / 4
		n := float32(math.Floor(float64((drift - phase) / every)))
		x := 0.12 + 0.76*float32(math.Mod(float64(0.37*float32(i)+0.618*n+0.2), 1))
		y := 0.1 + 0.8*float32(math.Mod(float64(0.29*float32(i)+0.414*n+0.5), 1))
		out[4*i], out[4*i+1], out[4*i+2], out[4*i+3] = x, y, n*every+phase, 0.9
	}
	return out
}

// nowPlayingPreview shows Now Playing in small: what the settings under
// it change, as they change it.
func (a *app) nowPlayingPreview(pinned bool) {
	panicStub()
}

// drawPreviewBar is Now Playing's progress in small: with the glow, and
// the smoke's point of light.
func drawPreviewBar(p *ui.Painter, r ui.Rect, glow float32, smoke bool) {
	y := r.Y + r.H/2
	p.Fill(ui.Rect{X: r.X, Y: y - 1.5, W: r.W, H: 3}, white.Alpha(0.22), 1.5)
	fill := ui.Rect{X: r.X, Y: y - 1.5, W: r.W * 0.44, H: 3}
	if glow > 0 {
		p.Shadow(fill, 1.5, 0, 0, 3+6*glow, 0, white.Alpha(0.55*glow))
	}
	p.Fill(fill, white, 1.5)
	d := float32(8)
	end := fill.X + fill.W
	if smoke {
		d = 10
		// The smoke trails off behind the light, wider as it thins.
		for i, long := range []float32{34, 74, 128} {
			long = min(long, fill.W)
			tall := 7 + 4*float32(i)
			p.Shadow(ui.Rect{X: end - long, Y: y - tall/2, W: long, H: tall}, tall/2, 0, -float32(i), 11+4*float32(i), 0, white.Alpha(0.42-0.1*float32(i)))
		}
	}
	dot := ui.Rect{X: end - d/2, Y: y - d/2, W: d, H: d}
	if smoke {
		p.Shadow(dot, d/2, 0, 0, 9, 1, white.Alpha(0.75))
	}
	p.Fill(dot, white, d/2)
}

// latentSettings set 隐现 out, under its card while it is the backdrop
// (on): a row that opens what it sets, each slider at its middle Folia's
// own. Values kept from before it opened (when it was a
// switch, turned off) go back to Folia's as it is first opened.
func (a *app) latentSettings(k *settingsKit, on bool) {
	panicStub()
}

// latentRows are the rows latentSettings opens, which set t.
func (a *app) latentRows(k *settingsKit, t *latentTune, shown bool) {
	panicStub()
}

// previewHeight is the height of Now Playing in small, and pinnedHeight
// that of it at the top of the view.
const (
	previewHeight = 296
	pinnedHeight  = 184
)

// placePreview notes where the preview, at r, stands in its page.
func (a *app) placePreview(r ui.Rect) {
	panicStub()
}

// previewPinned reports whether 播放页's page is scrolled past its preview
// but for as much of it as is pinned, which then stays at the top of the view, above the settings
// that pass under it: what they change shows as they change it.
func (a *app) previewPinned() bool {
	panicStub()
	var r0 bool
	return r0
}
