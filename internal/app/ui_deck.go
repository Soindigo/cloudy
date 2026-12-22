package app

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The home page leads with a desk calendar: the daily card and the style
// songs' page are its pages, bound at the top through a row of holes, the
// front one whole and the one under it showing a strip at its foot, named,
// over a board under them all. A page flips up and out, toward the
// listener, around its holes, till it is a line, and is gone; it comes
// back at the foot of the stack, fading in, and the next one rises into
// its place. A click on the strip flips, as does pulling the front page
// up, which follows the pointer, or the down key while it has the focus.
// Hovering the strip lifts the front page's foot, as a finger under it
// would; the first few times the calendar shows, it lifts by itself once,
// with a word on how to flip.

// deckPage is one of the calendar's pages.
type deckPage int8

const (
	deckDaily deckPage = iota
	deckStyle
	deckFM
	deckRadar
	deckWeek
)

// deckState is which page of the calendar is in front, the page flipping
// away and the one coming back at the foot, and the front page pulled up.
type deckState struct {
	front  deckPage
	chosen bool // front was picked, as the pages came

	leaving  deckPage
	flipping bool // leaving flips away
	arriving deckPage
	arrives  bool // arriving fades in at the foot, from the frame it starts
	arrived  bool // and it has started

	pulling bool
	lift    float32 // how far the front page is pulled up, 0 to 1
	// How far the front page is lifted, and the page flipping away, as
	// last built; and whether the strip was hovered.
	raised, gone float32
	stripHover   bool
	// The strip lifts the front page only once the pointer has left it
	// since the last flip.
	stripCool bool

	// The press on the front page: where the pointer was down the calendar
	// and how far the page was lifted then; the pointer now, and when it
	// last moved the page, and how fast the page lifts.
	pressed           bool
	pressY, pressLift float32
	pointer           func() float32
	pullAt            time.Time
	pullSpeed         float32

	// What a press or a key asked for, done once the calendar is built.
	flipNow, backNow bool
	// The front page was let go of, pulled: the release is no click.
	let bool

	// The lift by itself that shows the calendar flips, and the word with
	// it: asked for this launch, lifting, and the word showing.
	nudgeAsked, nudging, hint bool

	// The page a bookmark asked for, the pages before it flipping by in
	// turn; and whether the listener edits what the calendar holds.
	target             deckPage
	targeting, editing bool

	// How far the calendar has spread, 0 at rest to 1, as the pointer is
	// over it or its pages move (deckSpread).
	spread float32
}

// The calendar's measures.
const (
	deckSmallMin   = 400  // pages this wide, too narrow for what they show at the right, show a cover there
	deckSmallCover = 110  // this large
	deckPeek       = 16   // how much of the page under shows at the foot
	deckBoard      = 8    // and of the board under all the pages
	deckHoleY      = 12   // how far down the pages their holes are
	deckHoleR      = 3    // how big they are
	deckHoleGap    = 18   // and how far apart
	deckHover      = 0.16 // how far the front page lifts, the strip hovered
	deckNudge      = 0.26 // and by itself, to show it flips
	deckDepth      = 3200
	deckHints      = 3  // how many times it shows it flips
	deckTabW       = 26 // how far the bookmarks stand out at the right
	deckTabTop     = 14 // how far down the first is
	deckTabH       = 34 // how tall each is
	deckTabGap     = 3  // and how far apart
	deckEditH      = 26 // the one that edits the calendar
)

// deckSpring moves a page: it takes over from a pull at the pull's speed.
var deckSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 680 * time.Millisecond}}

// deckRiffle moves a page flipping by on the way to a bookmark's.
var deckRiffle = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}

// deckLift is a page lifted p of the way to edge on: the angle its foot
// turns up and out by, in degrees. The foot rises evenly with p, as the
// eye sees it, where the angle would rise slow, then all at once.
func deckLift(p float32) float32 {
	p = clamp01(p)
	return float32(math.Acos(float64(1-p)) * 180 / math.Pi)
}

// deckPages is the calendar's pages, those the listener keeps in it that
// have what they show, in their order; the first time there are some,
// the one in front is what plays, the style songs or the FM, the first
// page otherwise.
func (a *app) deckPages() []deckPage {
	var pages []deckPage
	for _, pg := range a.settings.deckOrder() {
		if a.settings.deckOn(pg) && a.deckHas(pg) {
			pages = append(pages, pg)
		}
	}
	d := &a.deck
	if len(pages) > 0 && !d.chosen {
		d.chosen = true
		d.front = pages[0]
		switch {
		case slices.Contains(pages, deckStyle) && a.queueIs(a.style.songs.Tracks):
			d.front = deckStyle
		case slices.Contains(pages, deckFM) && a.fmPlaying() != nil:
			d.front = deckFM
		}
	}
	return pages
}

// deckOrder is the pages from the one in front back.
func (a *app) deckOrder(pages []deckPage) []deckPage {
	at := 0
	for i, pg := range pages {
		if pg == a.deck.front {
			at = i
		}
	}
	order := make([]deckPage, 0, len(pages))
	for i := range pages {
		order = append(order, pages[(at+i)%len(pages)])
	}
	a.deck.front = order[0]
	return order
}

// deckNext flips the front page away, on from as far as it was pulled.
func (a *app) deckNext(order []deckPage) {
	panicStub()
}

// deckBack brings the page under all the others to the front, as the up
// key does: it rises into place without flipping.
func (a *app) deckBack(order []deckPage) {
	panicStub()
}

// deckLearned notes that the listener flipped a page, who needs showing
// no more.
func (a *app) deckLearned() {
	a.deck.hint = false
	if a.settings.DeckHints < deckHints {
		a.settings.DeckHints = deckHints
		a.settings.save()
	}
}

// grip is what pulls a page of the calendar: the page's card.
type grip interface {
	Dragged() (dx, dy float32, ok bool)
	DragEnded() (vx, vy float32, ok bool)
	Shortcut(mods ui.Modifiers, key ui.Key) bool
}

// deckGrip lets the front page, pg, be pulled up by its card g, its foot
// under the pointer: let go past two fifths of the way, or flung up, it
// flips away; short of that it falls back. The down key flips it and the
// up key brings the last page back.
func (a *app) deckGrip(g grip, pg deckPage) {
	d := &a.deck
	if pg != d.front || (d.flipping && d.leaving == pg) {
		return
	}
	// The foot follows the pointer as the window has it, read off the
	// calendar, which never turns: in the card's own axes, which turn
	// with it, the pointer runs off to nowhere once the foot passes it.
	reach := float32(dailyHeight - deckHoleY)
	if _, _, ok := g.Dragged(); ok && d.pointer != nil {
		y, now := d.pointer(), time.Now()
		if !d.pressed {
			d.pressed, d.pressY, d.pressLift = true, y, d.raised
		}
		moved := d.pressY - y
		if d.pulling || moved > 4 {
			l := clamp01(d.pressLift + moved/reach)
			if dt := float32(now.Sub(d.pullAt).Seconds()); d.pulling && dt > 0 && dt < 0.2 {
				d.pullSpeed = d.pullSpeed*0.4 + (l-d.lift)/dt*0.6
			}
			d.pulling, d.lift, d.pullAt = true, l, now
		}
	} else if d.pressed {
		// Let go without a drag that ended: a press that never moved.
		if _, _, ended := g.DragEnded(); !ended {
			d.pressed, d.pulling, d.pullSpeed = false, false, 0
		}
	}
	if _, _, ok := g.DragEnded(); ok {
		if d.pulling {
			d.let = true
			if d.lift > 0.4 || (d.pullSpeed > 1.5 && d.lift > 0.04) {
				d.flipNow = true
			}
		}
		d.pressed, d.pulling, d.pullSpeed = false, false, 0
	}
	if g.Shortcut(0, ui.KeyDown) {
		d.flipNow = true
	}
	if g.Shortcut(0, ui.KeyUp) {
		d.backNow = true
	}
}

// deckFlat reports whether the page pg lies flat, as its card's shadow
// does only then.
func (a *app) deckFlat(pg deckPage) bool {
	d := &a.deck
	if d.flipping && d.leaving == pg {
		return false
	}
	return pg != d.front || d.raised < 0.01
}

// homeDeck is the calendar at the head of the home page.
func (a *app) homeDeck(now time.Time) {
	panicStub()
}

// deckStrip is what shows on the strip of the page under the front one,
// in white as strong as ink: its name, and which page of how many is in
// front.
func deckStrip(order []deckPage, at int, ink float32) {
	ui.Row().Style(s.Position(s.Absolute), s.Left(dailyPadX), s.Right(dailyPadX), s.Top(6), s.Height(deckPeek), s.Align(s.Center), s.TextColor(white.Alpha(ink))).Children(func() {
		ui.Box().Style(s.Grow(1), s.Basis(0))
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Icon(iconUp).Style(s.Width(11), s.Height(11))
			ui.Text(deckName(order[1])).Style(s.FontSize(11), s.FontWeight(650), s.SingleLine(true))
		})
		ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.End)).Children(func() {
			ui.Textf("%d / %d", at, len(order)).Style(s.FontSize(11), s.FontFeatures("tnum"), s.SingleLine(true))
		})
	})
}

// deckShade darkens the page it is put on by alpha, from black.
func deckShade(alpha float32) {
	if alpha <= 0.003 {
		return
	}
	ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(dailyRadius), s.Background(s.RGBA(0, 0, 0, min(alpha, 0.9)))).PassThrough(true)
}

// deckEdge is a page's cut edge at its foot, catching the light, which
// tells it from the page under it of the same colors.
func deckEdge() {
	ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(ui.Rect{X: r.X, Y: r.Y + r.H - dailyRadius, W: r.W, H: dailyRadius}, 0, func() {
			p.Border(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, white.Alpha(0.22), 1, dailyRadius)
		})
	})
}

// deckHoles is the row of holes along the top of a page, through which
// the pages are bound: as dark as dark, the paper's cut edge catching the
// light under each, faint at rest and plain as the calendar spreads.
func deckHoles(dark float32) {
	lip := 0.28 * dark / deckHoleOpen
	ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(2*deckHoleY)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
		from := r.X + dailyRadius + 12
		span := r.W - 2*(dailyRadius+12)
		count := int(span/deckHoleGap) + 1
		gap := span / float32(max(1, count-1))
		y := r.Y + deckHoleY
		for i := range count {
			x := from + float32(i)*gap
			hole := ui.Rect{X: x - deckHoleR, Y: y - deckHoleR, W: 2 * deckHoleR, H: 2 * deckHoleR}
			p.Fill(hole, s.RGBA(0, 0, 0, dark), deckHoleR)
			p.Clip(ui.Rect{X: hole.X - 1, Y: y, W: hole.W + 2, H: deckHoleR + 2}, 0, func() {
				p.Border(ui.Rect{X: hole.X - 0.5, Y: hole.Y - 0.5, W: hole.W + 1, H: hole.H + 1}, white.Alpha(lip), 1, deckHoleR+0.5)
			})
		}
	})
}

// deckClicked reports whether the card of a page of the calendar was
// clicked, and not let go of after a pull.
func (a *app) deckClicked(clicked bool) bool {
	return clicked && !a.deck.let
}
