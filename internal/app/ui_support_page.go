package app

import (
	"bytes"
	"image"
	"log"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The support page: a head that says it in a word beside a cup of coffee
// and shows what came of it, the code kept covered until asked for, the
// wall, and what helps besides money, as tiles.

var (
	supportIconEye = strokeIcon(`<path d="M2.1 12.3a1 1 0 0 1 0-.6C3.6 7.6 7.5 5 12 5s8.4 2.6 9.9 6.7a1 1 0 0 1 0 .6C20.4 16.4 16.5 19 12 19s-8.4-2.6-9.9-6.7"/><circle cx="12" cy="12" r="3"/>`)
)

// supportReveal is how the code comes out from under its cover.
var supportReveal = ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// supportPage is the page: why, what came of it, the codes, the wall, and
// what helps besides money.
func (a *app) supportPage(k *settingsKit) {
	panicStub()
}

// supportWallCard is the thanks wall as the page shows it: the hall open
// now, or the one picked, and the way to the whole of it.
func (a *app) supportWallCard(k *settingsKit, wall *supportData) {
	panicStub()
}

// supportNya is nya's own picture, the one on GitHub and in the middle of
// the codes (support/nya.jpg), nil where the app has none.
var supportNya = sync.OnceValue(func() *ui.Bitmap {
	b, err := supportFiles.ReadFile("support/nya.jpg")
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		log.Printf("support: nya.jpg: %v", err)
		return nil
	}
	return ui.NewBitmap(img)
})

// nyaPortrait is nya's picture beside what nya says, as it signs it: a
// rounded square, as the picture's own, lifted off the card. The heart
// stands in where the app has no picture.
func nyaPortrait(size float32) {
	panicStub()
}

// supportHead is the page's head: what it asks in a word, nya's own, beside
// the cup, and under them what came of it and how many have helped.
func (a *app) supportHead(ink paneInk, wall *supportData) {
	dark := a.pal.dark
	fill, _ := a.cardColors()
	soft := style.Hex(pick2(dark, "#f4dfdf", "#5a3a3c"))
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Key("support-head").Style(style.Margin(4, 0, 0, 0), style.Radius(mainRadius), style.Background(fill)).Children(func() {
		top := ui.Column().Style(style.Height(cupArtH), style.Padding(32, 0, 0, 30), style.Align(style.Start))
		top.Draw(func(p *ui.Painter, r ui.Rect) { paintCup(p, r, dark) })
		top.Children(func() {
			// Clear of the cup, which stands at the right edge whatever the
			// width.
			room := top.LayoutBounds().W - 308
			if room <= 0 {
				room = 352
			}
			room = max(room, 232)
			title := float32(32)
			if room < 330 {
				title = 26
			}
			ui.Text("让 Cloudy 一直唱下去").Style(style.FontSize(title), style.FontWeight(700), style.LetterSpacing(-0.5), style.LineHeight(1.3), style.SingleLine(true))
			// TODO(mygo 1.0): .TextColor(soft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("Cloudy 是我业余时间一点点做出来的，一直免费、开源、没有广告。你的支持会变成更多的更新、更快的修复，也让我知道有人在听。").
				Style(style.FontSize(14), style.LineHeight(1.75), style.TextColor(soft), style.MaxWidth(room), style.Margin(10, 0, 0, 0))
			ui.Row().Style(style.Gap(12), style.Align(style.Center), style.Margin(20, 0, 0, 0)).Children(func() {
				nyaPortrait(52)
				ui.Column().Children(func() {
					ui.Text("nya").Style(style.FontSize(15), style.FontWeight(600))
					// TODO(mygo 1.0): .TextColor(soft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("Cloudy 的作者").Style(style.FontSize(12.5), style.TextColor(soft))
				})
			})
		})
		// What came of it: the updates, and from GitHub, the issues solved
		// and the pull requests merged, each a way there; and who helped.
		type stat struct {
			n           int
			label, link string
		}
		issues, prs := a.supportWorkCounts(wall)
		ui.Row().Children(func() {
			for _, s := range []stat{
				{a.supportUpdates(wall), "次更新", ""},
				{issues, "个 Issue 已解决", supportIssuesPage},
				{prs, "个 PR 已合并", supportPRsPage},
				{len(wall.Supporters), "位朋友支持过", ""},
			} {
				if s.n > 0 {
					// TODO(mygo 1.0): supportStat no longer takes a context: give the key to the element it makes with .Key
					a.supportStat(ink, s.n, s.label, s.link)
				}
			}
		})
	})
}

// supportStat is a number of the head, over what it counts; with a link,
// the way to what it counts on GitHub.
func (a *app) supportStat(ink paneInk, n int, label, link string) {
	panicStub()
}

// supportPay is the card of the codes: the code, covered until a click
// asks for it, the way to pay by it in three steps, and 爱发电.
func (a *app) supportPay(k *settingsKit, ink paneInk) {
	panicStub()
}

// supportCode is the code on its tint, covered at first: blurred past
// reading under a veil that says to click, and a click takes the cover
// off, as it fades away; shown, a click shows it large. The page covers
// it again each time it opens (st.shown).
func (a *app) supportCode(m struct {
	label, app string
	tint       style.Color
}, size float32) {
	panicStub()
}

// supportTile is a tile of what helps besides money: its mark on a round
// square of its color, and under it what to do, whole at any width; the
// whole tile is the button.
func (a *app) supportTile(ink paneInk, key, title string, icon *ui.SVG, tint style.Color, act func()) {
	panicStub()
}

// A hall that opened since the page last showed arrives once: the hall
// just full stays a moment with a light passing over it, then folds up into
// its strip, the new one showing under it.
type supportArrival struct {
	hall int       // the hall arriving; 0, none
	at   time.Time // when the light starts
}

const (
	supportArriveWait  = 350 * time.Millisecond // the page settles first
	supportArriveHold  = 1100 * time.Millisecond
	supportArriveEnter = 450 * time.Millisecond
)

// supportArriving says, for the hall open now, whether the hall before it
// is still held, how far the new one has come in (1, in), and 0 while an
// arrival is under way (-1, none).
func (a *app) supportArriving(open int) (held bool, enter float32, since float32) {
	c := ui.Current()
	st, s := &a.support, &a.settings
	if s.WallHall != open {
		if s.WallHall > 0 && open > s.WallHall && a.motion != motionOff {
			st.arrival = supportArrival{hall: open, at: c.Now().Add(supportArriveWait)}
		}
		s.WallHall = open
		s.save()
	}
	if st.arrival.hall != open {
		return false, 1, -1
	}
	el := c.Now().Sub(st.arrival.at)
	hold, in := supportArriveHold, supportArriveEnter
	if a.motion != motionFull {
		// Less motion: no light, no fold; the new hall fades in.
		hold, in = -supportArriveWait, 200*time.Millisecond
	}
	if el < hold {
		return true, 0, 0
	}
	x := clamp01(float32((el - hold).Seconds() / in.Seconds()))
	if x >= 1 {
		st.arrival = supportArrival{}
		return false, 1, -1
	}
	return false, 1 - (1-x)*(1-x)*(1-x), 0
}
