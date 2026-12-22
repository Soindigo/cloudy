package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/cloudmark"
)

// The hall of the thanks wall, as a small theatre: the stage under its
// lights, four rows of twenty-five seats curved round it, a face in each
// one taken, and a ticket that says whose the seat pointed at is. It is
// dark in both themes, as a theatre is.

// The hall as drawn, before it is scaled to the room there is: its size,
// and the arcs its rows sit on, round a point above the stage.
const (
	hallW, hallH        = 660, 388
	hallArc             = 0.5 // how far each row turns, in radians, each way
	hallRow0, hallRowBy = 566, 26
	hallCY              = -356
	hallSeat            = 17
	hallTicketH         = 58
	hallStageH          = 272
	hallBareH           = 316 // how tall it is without the ticket under its seats
)

// hallArt is the stage under its lights, the hall down to hallStageH.
var hallArt = themed(hallW, hallStageH, func(bool) string {
	beam := func(d, opacity string) string {
		return `<path d="` + d + `" fill="url(#b)" opacity="` + opacity + `"/>`
	}
	const scale = 1.0
	return `<defs><linearGradient id="b" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffd9e0" stop-opacity=".5"/><stop offset="1" stop-color="#ffd9e0" stop-opacity="0"/></linearGradient>` +
		`<radialGradient id="g" gradientUnits="userSpaceOnUse" cx="0" cy="0" r="1" gradientTransform="translate(330 0) scale(330 272)"><stop offset="0" stop-color="#5d4387"/><stop offset="1" stop-color="#5d4387" stop-opacity="0"/></radialGradient>` +
		`<linearGradient id="m" x1=".2" y1="0" x2=".7" y2="1"><stop offset="0" stop-color="#e4dcff"/><stop offset="1" stop-color="#ffa6b3"/></linearGradient></defs>` +
		`<rect width="660" height="272" fill="url(#g)"/>` +
		beam("M238 0L132 240H343L257 0Z", ".5") + beam("M422 0L528 240H317L403 0Z", ".5") + beam("M320 0L238 194H422L340 0Z", ".6") +
		`<path d="M198 126V142A132 23 0 0 0 462 142V126Z" fill="#5d4385"/><ellipse cx="330" cy="126" rx="132" ry="23" fill="#a077b4"/><ellipse cx="330" cy="124" rx="79" ry="12" fill="#ffd9e0" fill-opacity=".55"/>` +
		fmt.Sprintf(`<g transform="translate(%.1f %.1f) scale(%.1f)"><path d="%s" fill="url(#m)"/></g>`, 330-cloudmark.CX*scale, 74-cloudmark.CY*scale, scale, markD())
})

// hallStage is hallArt painted once, for the page and the whole wall alike:
// drawn anew at the wall's size it held the wall's first frame, on its way
// out, for 50 ms. It is nil until the frame after the first that asks.
func (a *app) hallStage(p *ui.Painter) *ui.Bitmap {
	st := &a.support
	if st.stage != nil {
		return st.stage.Bitmap()
	}
	const w, h = 2 * hallW, 2 * hallStageH
	st.stage = ui.NewCanvas(w, h)
	st.stage.Draw(p, func(cp *ui.Painter) { cp.Image(hallArt(true), ui.Rect{W: w, H: h}, ui.Contain) })
	p.AnimationFrame()
	return nil
}

// hallPlace is where seat i of a hall is, from the middle of its top edge,
// and how far it turns to face the stage, in degrees.
func hallPlace(i int, scale float32) (x, y, turn float32) {
	row, col := i/supportRowSeats, i%supportRowSeats
	half := float64(supportRowSeats-1) / 2
	at := (float64(col) - half) / half * hallArc
	arc := float64(hallRow0 + row*hallRowBy)
	return scale * float32(arc*math.Sin(at)), scale * float32(hallCY+arc*math.Cos(at)), float32(-at * 180 / math.Pi)
}

// A hallView is a hall to draw.
type hallView struct {
	hall, open, next int         // the hall shown, the one open now, the next seat's number
	seated           []supporter // everyone, in seat order
	swept            time.Time   // when a light passes over it, if one does
	radii            [2]float32  // its corners, above and below
	enter            float32     // how far its seats have come in
	bare             bool        // the ticket is drawn elsewhere (supportTicket)
	pick             func(hall int)
}

// supportHallView draws a hall width wide at scale: its seats, the switch
// between the halls where there is more than one, and the ticket of the
// seat pointed at, or chosen, or the next one. It returns that seat.
func (a *app) supportHallView(v hallView, width, scale float32) int {
	panicStub()
	var r0 int
	return r0
}

// supportHalls is the switch between the halls, over the corner of the one
// shown: how full each is said of the one chosen.
func (a *app) supportHalls(v hallView) {
	panicStub()
}

// supportTicket is the ticket of seat no: its number, whose it is and
// where it stands.
func (a *app) supportTicket(v hallView, no int) {
	ink, soft := style.Hex("#2a2147"), style.Hex("#665a78")
	row, seat := seatPlace(no)
	title, at := "空座", fmt.Sprintf("第 %d 排 %d 座", row, seat)
	dot := style.Hex("#a59db5")
	if no == v.next {
		title, at, dot = "下一个座位", at+"，留给你", style.Hex("#f0525b")
	}
	for _, s := range v.seated {
		if s.No == no {
			title, dot = s.Name, supportTint(s.Name)
		}
	}
	ui.Row().Style(style.NoShrink(true), style.Width(268), style.Height(hallTicketH), style.Radius(14), style.Align(style.Center), style.Background(style.Hex("#fff8f4")), style.TextColor(ink), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 22, Spread: -4, Color: style.RGBA(10, 6, 24, 0.5)})).
		Draw(func(p *ui.Painter, r ui.Rect) {
			for y := r.Y + 9; y < r.Y+r.H-9; y += 7 {
				p.Fill(ui.Rect{X: r.X + 88, Y: y, W: 2, H: 4}, style.Hex("#cdbfd2"), 1)
			}
		}).Children(func() {
		ui.Row().Style(style.Width(88), style.NoShrink(true), style.Justify(style.Center)).Children(func() {
			supportNum(seatNo(no), 32)
		})
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Padding(0, 14)).Children(func() {
			ui.Row().Style(style.Gap(7), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(9), style.Height(9), style.Radius(999), style.NoShrink(true), style.Background(dot))
				ui.Text(title).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
			})
			ui.Text(at).Style(style.FontSize(12), style.TextColor(soft), style.SingleLine(true))
		})
	})
}

// supportSweep is the light that passes once over a hall just full, from
// its first seat's corner to its last, on seat i of it.
func supportSweep(i int, from time.Time) {
	row, col := float32(i/supportRowSeats), float32(i%supportRowSeats)
	u := (col/float32(supportRowSeats-1) + row/float32(supportBlock/supportRowSeats-1)) / 2
	ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0)).Draw(func(p *ui.Painter, r ui.Rect) {
		t := float32(p.Now().Sub(from).Seconds()) / supportSweepTime
		if t < 0 || t > 1 {
			return
		}
		band := t*1.5 - 0.25
		if k := 1 - abs32(u-band)/0.2; k > 0 {
			p.Fill(r, white.Alpha(0.6*k), r.W/2)
		}
		p.AnimationFrameRate(60)
	})
}

// supportSweepTime is how long the light takes over the hall, in seconds.
const supportSweepTime = 0.7
