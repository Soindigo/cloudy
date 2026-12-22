package app

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 系统's picture is a desktop in small, with Cloudy's window, its icons and
// the system's media controls on it: closing the window there shows what
// 点击关闭按钮时 has it do. It touches nothing outside the picture.

// deskAt is where Cloudy is on the desktop drawn.
type deskAt int

const (
	deskOpen deskAt = iota // its window is open
	deskTray               // hidden to the tray
	deskGone               // quit
)

const deskArtH = 330

// deskMove is how long the window takes to its icon.
const deskMove = 360 * time.Millisecond

// deskHills are the wallpaper's hills, stretched over its width.
var deskHills = themed(660, deskArtH, func(bool) string {
	return `<path d="M0 214C120 160 210 250 340 206S560 150 660 196V330H0Z" fill="#2c6470" fill-opacity=".8"/><path d="M0 262C150 224 260 292 420 250S600 232 660 246V330H0Z" fill="#1d4656"/>`
})

// sampleArt is a cover, for the pictures to have one while nothing plays.
var sampleArt = themed(96, 96, func(bool) string {
	return `<rect width="96" height="96" fill="#e7a98b"/><circle cx="62" cy="36" r="17" fill="#fff0d9"/><path d="M0 62C24 48 44 66 66 56S90 54 96 58V96H0Z" fill="#a25b6d"/><path d="M0 78C26 66 52 84 96 72V96H0Z" fill="#553c63"/>`
})

// sampleSong is what the pictures say plays: what does, or a song made up.
func (a *app) sampleSong() (name, artist, cover string) {
	if t := a.pl.Current(); t != nil && t.Name != "" {
		if len(t.Artists) > 0 {
			artist = t.Artists[0].Name
		}
		return t.Name, artist, t.Album.ImageURL
	}
	return "把晚风调小一点", "示例歌曲", ""
}

// sampleCover is that song's cover.
func (a *app) sampleCover(size, radius float32) ui.Element {
	if _, _, url := a.sampleSong(); url != "" {
		return a.cover(url, int(size*2), size, radius).Style(style.NoShrink(true))
	}
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, radius, func() { p.Image(sampleArt(true), r, ui.Cover) })
	})
}

// deskPicture is the desktop.
func (a *app) deskPicture(k *settingsKit) {
	panicStub()
}

// settingsSystemPage is 系统: the window and what of Cloudy the system
// shows, then how it starts.
func (a *app) settingsSystemPage(k *settingsKit) {
	panicStub()
}
