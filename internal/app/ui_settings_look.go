package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 外观's picture is Cloudy's window in small, as the settings under it have
// it: its theme, its accent, what it is made of and how its bar lies.

const lookArtH = 306

// lookPage is what the window in small shows: some playlists.
var lookPage = []struct{ name, from, to string }{
	{"晨间通勤", "#d98e73", "#7b4a69"}, {"雨天书店", "#6c93b8", "#2f4a72"},
	{"深夜电台", "#7b6ac2", "#2e2759"}, {"周末厨房", "#d9b466", "#8a5a34"},
}

// lookPicture is that window.
func (a *app) lookPicture(k *settingsKit) {
	panicStub()
}

// lookGlow is the cover's colors in soft lights, for the window in small to
// be of global glass over.
func lookGlow(tint style.Color, dark bool) *ui.SVG {
	k := lookGlowKey{tint, dark}
	if lookGlowOf.svg == nil || lookGlowOf.key != k {
		body := ""
		for i, l := range []struct {
			x, y, r int
			c       style.Color
		}{{130, 60, 200, tint.Mix(white, 0.3)}, {520, 50, 230, tint.Mix(style.Hex("#6a4fb0"), 0.5)}, {360, 270, 260, tint.Mix(style.Hex("#3c4fa8"), 0.55)}} {
			hex := fmt.Sprintf("#%02x%02x%02x", l.c.R, l.c.G, l.c.B)
			body += fmt.Sprintf(`<radialGradient id="g%d" gradientUnits="userSpaceOnUse" cx="%d" cy="%d" r="%d"><stop offset="0" stop-color="%s" stop-opacity=".85"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient><path d="M0 0H588V262H0Z" fill="url(#g%d)"/>`,
				i, l.x, l.y, l.r, hex, hex, i)
		}
		lookGlowOf.key, lookGlowOf.svg = k, artSVG(588, 262, body)
	}
	return lookGlowOf.svg
}

type lookGlowKey struct {
	tint style.Color
	dark bool
}

// lookGlowOf is the last made, for the color it is of.
var lookGlowOf struct {
	key lookGlowKey
	svg *ui.SVG
}

// lookDisc is the bar's cover, turning as it does while music plays.
func (a *app) lookDisc(size float32) {
	var bmp *ui.Bitmap
	if _, _, url := a.sampleSong(); url != "" {
		bmp = bitmap(a.art.get(sizedImage(url, 120), false))
	}
	spins := a.spins() && a.supportMoves()
	ui.Box().Key("disc").Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		angle := float32(0)
		if spins {
			angle = 360 * wave(p, 9)
			p.RepaintAfter(50 * time.Millisecond)
		}
		p.Clip(r, size/2, func() {
			p.Transform(ui.Rotation(angle).Around(r.X+size/2, r.Y+size/2), func() {
				if bmp != nil {
					p.Image(bmp, r, ui.Cover)
					return
				}
				p.Image(sampleArt(true), r, ui.Cover)
			})
		})
	})
}

// 首页与侧栏's picture is the home page with its sidebar in small, as they
// are set: each of its three parts, chosen there or in the tabs under it,
// has the list of what it holds under them.
type homePart int

const (
	partSide homePart = iota
	partDeck
	partSections
)

const homeArtH = 356

// deckTints are the pages' bookmarks in the picture.
var deckTints = map[deckPage]style.Color{
	deckDaily: style.Hex("#3f6a60"), deckStyle: style.Hex("#8a6a3c"), deckRadar: style.Hex("#4d6591"), deckFM: style.Hex("#7a5488"), deckWeek: style.Hex("#96565b"),
}

func (a *app) homePicture(k *settingsKit) {
	panicStub()
}

// settingsHomePage is 首页与侧栏.
func (a *app) settingsHomePage(k *settingsKit) {
	panicStub()
}
