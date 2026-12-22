package app

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// countBadge is how many wait in what a capsule opens, as a small capsule
// of the accent: the caller places it.
func countBadge(n int, bg, ink s.Color) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// countBadgeWidth is about how wide countBadge of n is, with its margin, for
// a row that makes room for it; none, 0.
func countBadgeWidth(n int) float32 {
	if n <= 0 {
		return 0
	}
	return 6 + max(15, 8+6.5*float32(len(countText(n))))
}

func countText(n int) string {
	if n >= 100 {
		return "99+"
	}
	return strconv.Itoa(n)
}

// One quiet NetEase-style badge for conversations.
func privateUnreadBadge(count int, label string) {
	panicStub()
}
