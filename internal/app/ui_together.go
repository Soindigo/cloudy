package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// togetherDialog is the panel of 一起听, flown out of the row of the song
// menu, or the avatars of the bar and Now Playing, that opened it: to
// start, waiting for the other member, or listening together.
func (a *app) togetherDialog() {
	panicStub()
}

// togetherStartView offers the ways in: an invitation found on the
// clipboard, the friends to invite, a link to send or one to paste.
func (a *app) togetherStartView(ink paneInk) {
	panicStub()
}

// togetherBusy says what is on its way.
func togetherBusy(ink paneInk, msg string) {
	// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(msg).Key("busy").Style(s.FontSize(12), s.TextColor(ink.muted), s.Padding(8, 10, 0, 10))
}

// togetherFriends lists those the listener talks to in private messages,
// to invite: NetEase sends them the invitation.
func (a *app) togetherFriends(ink paneInk) {
	t := &a.together
	if len(t.friends) == 0 {
		return
	}
	// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("邀请好友").Key("friends").Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(ink.muted), s.Padding(6, 10, 4, 10))
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, u := range t.friends {
		row := ui.Row().Key(u.ID).Style(s.Height(44), s.Padding(0, 10, 0, 10), s.Gap(10), s.Radius(14), s.Align(s.Center))
		row.Children(func() {
			a.avatar(u.ImageURL, 28, ink.hover)
			ui.Text(u.Name).Style(s.FontSize(13), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
			label, done := "邀请", t.invited[u.ID]
			if done {
				label = "已邀请"
			}
			// TODO(mygo 1.0): settingAction no longer takes a context: give the key to the element it makes with .Key
			settingAction(ink, a.pal.accent, label, nil, done || t.busy != "", false).OnClick(func() {
				a.togetherInvite(u.ID)
			})
		})
	}
}

// togetherSeats is the two of a room, side by side, or one by the other's
// empty seat; met draws them together.
func (a *app) togetherSeats(ink paneInk, other *music.User) {
	me := ""
	if a.profile != nil {
		me = a.profile.ImageURL
	}
	gap := float32(16)
	if other != nil {
		gap = 0
	}
	ui.Row().Key("seats").Style(s.Padding(26, 0, 12, 0), s.Gap(gap), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		a.avatar(me, 46, ink.hover)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if other == nil {
			// TODO(mygo 1.0): .Border(ink.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			seat := ui.Box().Key("empty").Style(s.Width(46), s.Height(46), s.Radius(999), s.BorderWidth(1.5), s.BorderColor(ink.faint), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
			seat.Children(func() {
				// TODO(mygo 1.0): .TextColor(ink.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(iconPlus).Style(s.Width(18), s.Height(18), s.TextColor(ink.faint))
			})
			return
		}
		ui.Box().Key("other").Style(s.Margin(0, 0, 0, -12), s.NoShrink(true)).Children(func() {
			a.avatar(other.ImageURL, 46, ink.hover)
		})
	})
}

// togetherWaitView waits for the other member: the link again, to send,
// the friends to invite, and a way out.
func (a *app) togetherWaitView(ink paneInk) {
	panicStub()
}

// togetherRoomView is the two listening: whether the two are in step, how
// long they have listened, their list, and the way out.
func (a *app) togetherRoomView(ink paneInk) {
	panicStub()
}

// togetherSoFar says how long the two have listened, and to how many songs.
func togetherSoFar(d time.Duration, songs int) string {
	if d < time.Minute {
		return "刚刚开始"
	}
	return fmt.Sprintf("一起听了 %s，%d 首", togetherLength(d), max(songs, 1))
}

// togetherLength says d in hours and minutes: 1 小时 12 分钟.
func togetherLength(d time.Duration) string {
	m := int(d / time.Minute)
	switch {
	case m < 1:
		return "不到 1 分钟"
	case m < 60:
		return fmt.Sprintf("%d 分钟", m)
	case m%60 == 0:
		return fmt.Sprintf("%d 小时", m/60)
	}
	return fmt.Sprintf("%d 小时 %d 分钟", m/60, m%60)
}

// togetherEndDialog says the room ended, and how long the two listened.
func (a *app) togetherEndDialog() {
	panicStub()
}

// togetherHeard says what the two heard together this time.
func togetherHeard(songs int64, d time.Duration) string {
	if songs > 0 {
		return fmt.Sprintf("这次你们一起听了 %d 首，%s", songs, togetherLength(d))
	}
	return "这次你们一起听了 " + togetherLength(d)
}

// togetherAvatarsWidth is how wide togetherAvatars of size is.
func togetherAvatarsWidth(size float32) float32 {
	return 10 + size + (size + 3) - size/3
}

// togetherAvatars is the two of a room, one over the other, for the bar and
// Now Playing while the listener is in one: pressed, it opens the panel.
// The other's seat is empty until they come in, and greyed while the room
// does not answer.
func (a *app) togetherAvatars(size float32, color s.Color, ring s.Color) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}
