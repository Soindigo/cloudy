package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The login window's motion (#665), after Folia's. Each source has a color,
// which the window takes on as it is picked. The side comes in anew as what
// it shows changes; the code's modules come and go as particles
// (ui_login_qr.go), and the color fills the code's tile once it is scanned. A sign-in that goes
// through floods the window with the color, the account landing in it;
// when that account is Cloudy's own, the window leaves and the account flies
// out of it to the account row at the foot of the sidebar, which takes it
// with a ring. Making a source the main one sends its account there too,
// and the window turns to the new source from there as it lands.
//
// With 精简 motion the side only fades, and nothing floods or flies; with
// none, nothing moves.

// How long the parts take.
const (
	loginRise   = 300 * time.Millisecond // the side coming in, as what it shows changes
	loginFill   = 420 * time.Millisecond // the color filling the code's tile, once scanned
	loginReveal = 480 * time.Millisecond // a code a plugin answers as a picture uncovered from its top left corner

	// A sign-in gone through, from when it did: the color fills the
	// window, the account lands, the window stays a moment and leaves, or
	// the color goes and the window stays.
	doneFlood = 460 * time.Millisecond
	doneLeave = 1260 * time.Millisecond
	doneGone  = 300 * time.Millisecond // the window leaving, or the color going
	doneStays = 1500 * time.Millisecond

	accountFly  = 520 * time.Millisecond // an account on its way to the account row
	accountRing = 700 * time.Millisecond // the ring there as it lands

	loginRowStep = 54 // a row of the login window's list and the gap after it
)

// neteaseColor is NetEase's red; neutralColor that of a source that names
// none.
var (
	neteaseColor = style.RGB(229, 72, 77)
	neutralColor = style.RGB(93, 93, 102)
)

// loginMotion is what the login window's motion keeps from frame to frame.
type loginMotion struct {
	scene   string    // what the side shows
	sceneAt time.Time // since when
	within  bool      // it is the same sign-in still, under the switch between its ways
	tiled   bool      // the side has the code's tile
	stays   bool      // which stays where it is, within a sign-in
	scanAt  time.Time // when the code was scanned, or signed in straight from waiting
	rows    map[string]int
	panel   ui.Rect // the window, laid out last
	tile    ui.Rect // the code's tile, laid out last
	face    ui.Rect // the account's picture on the side, laid out last
	filled  bool    // the tile took the color, scanned
	qr      qrTileState

	done     loginDone
	through  bool      // the window left as the account flew out, faded already
	mainLeft time.Time // when the window began to leave for 设为主平台
	mainThen func()    // what follows once it has, with 精简 motion

	fly       accountFlight
	slot      ui.Rect   // the picture in the account row, laid out last
	landed    time.Time // when an account last came down on it
	ringColor style.Color
}

// loginDone is a sign-in that went through, from at.
type loginDone struct {
	at              time.Time
	id, name        string
	picture, letter string
	color           style.Color
	out             bool    // the account leaves the window for the account row
	from            float32 // how far round the color was already, in the tile
	pic             ui.Rect // where the account landed in the window
}

// accountFlight is an account on its way to the account row.
type accountFlight struct {
	at              time.Time
	from            ui.Rect
	picture, letter string
	color           style.Color
	then            func() // what happens as it lands
}

// sourceColor is the color of the source id: NetEase's red, or what the
// plugin's manifest names, or a quiet grey.
func (a *app) sourceColor(id string) style.Color {
	if id == music.NetEase {
		return neteaseColor
	}
	if p := a.plugins.installed[id]; p != nil {
		if c, ok := hexColor(p.Manifest().Color); ok {
			return c
		}
	}
	return neutralColor
}

// hexColor reads #rrggbb.
func hexColor(s string) (style.Color, bool) {
	s, ok := strings.CutPrefix(strings.TrimSpace(s), "#")
	if !ok || len(s) != 6 {
		return style.Color{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return style.Color{}, false
	}
	return style.RGB(uint8(v>>16), uint8(v>>8), uint8(v)), true
}

// colorSurface is the face of a source's color: lighter at its top left,
// darker at its bottom right, in the same hue.
func colorSurface(c style.Color) ui.LinearGradient {
	return ui.LinearGradient{From: c.Mix(white, 0.16), To: c.Mix(style.RGB(0, 0, 0), 0.24), Angle: 135, Oklab: true}
}

// part is how far a change from from to to has gone by t, eased.
func part(t, from, to time.Duration, ease func(float32) float32) float32 {
	return ease(clamp01(float32(t-from) / float32(to-from)))
}

func linear(t float32) float32 { return t }

// easeOutQuint leaves fast and settles softly: for what arrives.
func easeOutQuint(t float32) float32 {
	t = 1 - clamp01(t)
	return 1 - t*t*t*t*t
}

// easeInOutCubic is slow at both ends: for what leaves one place for
// another.
func easeInOutCubic(t float32) float32 {
	t = clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - u*u*u/2
}

func rectCenter(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }

// loginSceneOf names what the side shows for s, for it to come in anew as
// that changes.
func (a *app) loginSceneOf(s *loginSource) string {
	if s == nil {
		return ""
	}
	step := "out"
	l, pl := &a.login, &a.pluginUI.login
	switch {
	case s.main && a.plugins.mainSwitching:
		step = "switching"
	case s.p == nil && (s.prof == nil || l.finished):
		step = loginStep(l.cookie && !l.finished, l.finished, l.err != "", l.scanned, l.code != nil)
	case s.p != nil && pl.open && pl.p == s.p:
		step = loginStep(false, pl.finished, pl.err != "", pl.scanned, pl.code != nil || pl.picture != nil)
	case s.prof != nil:
		step = "account"
	}
	return s.id + ":" + step
}

func loginStep(cookie, finished, failed, scanned, code bool) string {
	switch {
	case cookie:
		return "cookie"
	case finished:
		return "done"
	case failed:
		return "failed"
	case scanned:
		return "scanned"
	case code:
		return "code"
	}
	return "waiting"
}

// loginSee notes what the side shows, and moves it in as that changes:
// risen a little and faded, as content arriving.
func (a *app) loginSee(side ui.Element, scene string) {
	c := ui.Current()
	m := &a.lm
	now := c.Now()
	if scene != m.scene {
		// The switch between the ways to sign in, once it is in, stays as
		// what is under it changes.
		was, step, _ := strings.Cut(m.scene, ":")
		is, _, _ := strings.Cut(scene, ":")
		m.within = was == is && step != "out" && step != "account" && step != "switching" &&
			a.pluginUI.login.open && len(a.pluginUI.login.methods) > 1 && (m.within || now.Sub(m.sceneAt) >= loginRise)
		m.stays = m.within && m.tiled
		if m.scene != "" && a.motion != motionOff && !strings.HasSuffix(scene, ":done") {
			m.sceneAt = now
		}
		if strings.HasSuffix(scene, ":scanned") || strings.HasSuffix(scene, ":done") && !strings.HasSuffix(m.scene, ":scanned") {
			m.scanAt = now
		}
		m.scene = scene
		if !strings.HasSuffix(scene, ":scanned") && !strings.HasSuffix(scene, ":done") {
			m.filled = false
		}
	}
	if !m.within {
		a.loginRiseIn(side)
	}
}

// loginRiseIn has el come in with the scene.
func (a *app) loginRiseIn(el ui.Element) {
	panicStub()
}

// loginTint washes the window in the color of the source picked, from its
// top right corner, the color moving over as another is picked.
func (a *app) loginTint(id string) {
	panicStub()
}

// loginTileMotion moves the code's tile: it notes where the tile is, for
// the flood, and while scanned fills it with the source's color from its
// middle, under what stands on it, once the modules gathered half way.
func (a *app) loginTileMotion(tile ui.Element, id string, scanned bool) {
	panicStub()
}

// loginReveal uncovers a code that just came, from its top left corner to
// its bottom right, drawn over it.
func (a *app) loginRevealOver(tile ui.Element) {
	panicStub()
}

// uncovered is the part of r beyond the line x+y = d, from r's corner.
func uncovered(r ui.Rect, d float32) *ui.Path {
	if d >= r.W+r.H {
		return nil
	}
	corners := [][2]float32{{0, 0}, {r.W, 0}, {r.W, r.H}, {0, r.H}}
	var pts [][2]float32
	beyond := func(q [2]float32) bool { return q[0]+q[1] >= d }
	for i, q := range corners {
		n := corners[(i+1)%4]
		if beyond(q) {
			pts = append(pts, q)
		}
		if beyond(q) != beyond(n) {
			t := (d - q[0] - q[1]) / (n[0] + n[1] - q[0] - q[1])
			pts = append(pts, [2]float32{lerp(q[0], n[0], t), lerp(q[1], n[1], t)})
		}
	}
	if len(pts) < 3 {
		return nil
	}
	path := &ui.Path{}
	path.MoveTo(r.X+pts[0][0], r.Y+pts[0][1])
	for _, q := range pts[1:] {
		path.LineTo(r.X+q[0], r.Y+q[1])
	}
	return path.Close()
}

// loginWentThrough begins the flood of a sign-in to the source id that went
// through, as prof. It reports whether the window's motion takes over from
// here, closing it or not: with full motion only.
func (a *app) loginWentThrough(id string, prof *music.Account) bool {
	if a.motion != motionFull {
		return false
	}
	name := id
	for _, s := range a.loginSources() {
		if s.id == id {
			name = s.name
		}
	}
	who, picture := name, ""
	if prof != nil {
		who, picture = cmp0(prof.Name, name), prof.ImageURL
	}
	from := float32(0)
	if a.lm.filled {
		from = 1
	}
	a.lm.done = loginDone{at: time.Now(), id: id, name: who, picture: picture, letter: firstLetter(name),
		color: a.sourceColor(id), out: id == accountSource() && a.lm.slot.W > 0, from: from}
	a.redraw()
	return true
}

func cmp0(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func firstLetter(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}

// loginLeaving is how far the window has left as the account flew out of
// it, from 0 to 1: it grows a little and fades, as passed through.
func (a *app) loginLeaving(now time.Time) float32 {
	if m := &a.lm; !m.mainLeft.IsZero() {
		return part(now.Sub(m.mainLeft), 0, doneGone, smoothstep01)
	}
	d := &a.lm.done
	if d.at.IsZero() || !d.out {
		return 0
	}
	return part(now.Sub(d.at), doneLeave, doneLeave+doneGone, smoothstep01)
}

func smoothstep01(t float32) float32 { return smoothstep(0, 1, t) }

// loginDoneView draws the flood of the sign-in gone through over the
// window, while it plays, and moves it on: the account off to the account
// row, the window closed or left on the account.
func (a *app) loginDoneView() {
	panicStub()
}

// loginDoneFace is what the flood shows: the source's letter as a large
// quiet mark, the account landing, a tick, and two lines.
func (a *app) loginDoneFace(g time.Duration, words, tileY, ph float32) {
	panicStub()
}

// accountPicture is an account's picture, round, size across, or its
// source's letter on its color where it has none. It asks for one size of
// the picture, whatever size it shows at, as it shrinks on its way.
func (a *app) accountPicture(url, letter string, color style.Color, size float32) {
	panicStub()
}

// accountFlightView draws the account on its way to the account row, over
// all else, and the ring there as it lands.
func (a *app) accountFlightView() {
	panicStub()
}

// accountFlying reports whether an account is on its way to the account
// row, which hides its picture until it lands.
func (a *app) accountFlying() bool { return !a.lm.fly.at.IsZero() }

// makeMain makes the source of s the main one, and closes the window: it
// grows a little and fades as it does after a sign-in, while the account
// flies from its picture to the account row; the main window turns to the
// new source as it lands, a round of it growing out of the account row (the
// owner's one exception to that being for light and dark, 2026-12-21). 精简
// fades the window, then reveals; with no motion it switches and closes.
func (a *app) makeMain(s loginSource, button ui.Element) {
	c := ui.Current()
	change := func() {
		if err := a.setMainSource(s.id); err != nil {
			a.say("plugin", pluginError(err))
		}
	}
	reveal := func() {
		if a.lm.slot.W > 0 {
			a.revealChange(a.lm.slot, change)
		} else {
			change()
		}
	}
	m := &a.lm
	if a.motion == motionOff || !m.mainLeft.IsZero() || !m.fly.at.IsZero() {
		change()
		a.login.open = false
		return
	}
	m.mainLeft = c.Now()
	from := m.face
	if from.W == 0 {
		b := button.Bounds()
		size := min(b.H, float32(40))
		cx, cy := rectCenter(b)
		from = ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
	}
	if a.motion != motionFull || m.slot.W == 0 || from.W == 0 {
		m.mainThen = reveal
		return
	}
	picture, name := "", s.name
	if s.prof != nil {
		picture, name = s.prof.ImageURL, cmp0(s.prof.Name, s.name)
	}
	m.fly = accountFlight{at: c.Now(), from: from, picture: picture, letter: firstLetter(name), color: a.sourceColor(s.id), then: reveal}
}

// mainLeaving closes the window once it has left for 设为主平台.
func (a *app) mainLeaving() {
	panicStub()
}

// loginRowMoved slides a row of the login window's list to where it is
// now, from where it was, as the main source goes to the top.
func (a *app) loginRowMoved(row ui.Element, id string, at int, next map[string]int) {
	panicStub()
}

// loginLens is the highlight under the row picked, which slides from one
// to the next, a bar of the source's color at its start.
func (a *app) loginLens(ink paneInk, at int, id string) {
	panicStub()
}

// accountSlot builds the picture of the account row, noting where it is for
// an account to fly to, and hides it while one is on its way.
func (a *app) accountSlot(picture func()) {
	panicStub()
}

// scannedFace stands on the code's tile once it is scanned: who scanned it,
// or a phone where the service doesn't say, white on the source's color,
// or dark on the paling code with no motion.
func (a *app) scannedFace(picture, name string) {
	panicStub()
}

func (a *app) scannedFaceOf(ink style.Color, picture, name string) {
	panicStub()
}

// loginTilePop brings the code's tile in from a little smaller, as it first
// shows for a sign-in.
func (a *app) loginTilePop(tile ui.Element) {
	panicStub()
}
