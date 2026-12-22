package app

import (
	"fmt"
	"log"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The thanks wall: a hall of seats (ui_support_hall.go), one for each
// supporter in the order they came, and in the whole wall their names under
// it, each with its number.

// supportNumFamily is the family of the wall's numbers: Barlow Condensed
// SemiBold (SIL OFL 1.1, support/BarlowCondensed-OFL.txt), narrow figures
// as on a ticket.
const supportNumFamily = "Cloudy Numerals"

// supportNumerals registers the numbers' font, the first time the wall
// shows.
var supportNumerals = sync.OnceFunc(func() {
	b, err := supportFiles.ReadFile("support/BarlowCondensed-SemiBold.ttf")
	if err == nil {
		err = ui.RegisterFont(b, supportNumFamily)
	}
	if err != nil {
		log.Printf("support: numerals: %v", err)
	}
})

// supportNum is text in the numbers' font.
func supportNum(s string, size float32) ui.Element {
	supportNumerals()
	return ui.Text(s).Style(style.Font(supportNumFamily), style.FontSize(size), style.FontWeight(600), style.FontFeatures("tnum"))
}

// seatNo is a seat's number as the wall writes it: 007.
func seatNo(no int) string { return fmt.Sprintf("%03d", no) }

// hallRange is the numbers of hall h's seats: No.101 – 200.
func hallRange(h int) string {
	return fmt.Sprintf("No.%s – %s", seatNo(hallFirst(h)), seatNo(hallFirst(h)+supportBlock-1))
}

// supportSeatRows are names in rows of three, each with its round and its
// number: a click has its seat's ticket show, and the whole name where the
// row cuts it short.
func (a *app) supportSeatRows(ink paneInk, seated []supporter) {
	ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.GapX(8), style.GapY(8)).Children(func() {
		for _, s := range seated {
			// TODO(mygo 1.0): supportSeatRow no longer takes a context: give the key to the element it makes with .Key
			a.supportSeatRow(ink, s, 54, 32, 14, 21)
		}
	})
}

func (a *app) supportSeatRow(ink paneInk, s supporter, height, round, font, num float32) {
	panicStub()
}

// wallHeadH is how tall the strip between the hall and the names is.
const wallHeadH = 84

// supportWallDialog is the whole wall, 进场看全部's: one hall, as wide as
// the pane, and the name of everyone in it under it. A seat clicked shows
// in the list, and a name clicked on the ticket.
func (a *app) supportWallDialog() {
	panicStub()
}

// supportNoOne says that a hall has no one in it yet.
func supportNoOne(hall, next int) string {
	if next == 1 {
		return "还没有人入座。第一个支持的朋友，会坐在 No.001。"
	}
	return fmt.Sprintf("%s刚开放，下一位支持的朋友会坐在 No.%s。", hallName(hall), seatNo(next))
}
