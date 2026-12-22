package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// albumTitle heads an album's songs in a list sorted by album: its cover,
// its name, which opens it when NetEase knows it, and what it holds.
func (a *app) albumTitle(g albumGroup, first bool) {
	p := a.pal
	top := float32(22)
	if first {
		top = 8
	}
	ui.Row().Key(fmt.Sprint("album-title-", g.start)).Style(s.Padding(top, 12, 8, 12), s.Gap(12), s.Align(s.Center)).Children(func() {
		a.cover(g.cover, 96, 40, 8)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			title := ui.RichText(func() {}).Style(s.FontSize(15), s.FontWeight(700), s.TextColor(p.text), s.SingleLine(true))
			title.Children(func() {
				switch {
				case !g.album.IsZero():
					// TODO(mygo 1.0): link no longer takes a context: give the key to the element it makes with .Key
					a.link(g.name, p.text, p.accent, route{page: pageAlbum, ref: g.album})
				case !g.artistRef.IsZero():
					// TODO(mygo 1.0): link no longer takes a context: give the key to the element it makes with .Key
					a.link(g.name, p.text, p.accent, route{page: pageArtist, ref: g.artistRef})
				default:
					ui.Text(g.name)
				}
			})
			// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%s · %d 首 · %s", g.artist, g.n, albumLength(g.length)).
				Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
		})
	})
}

// albumLength says how long an album's songs in a list are, as its title
// does: minutes, or hours and minutes.
func albumLength(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d 分钟", max(m, 1))
	}
	return fmt.Sprintf("%d 小时 %d 分钟", m/60, m%60)
}

// albumIndexButton opens the albums of a list sorted by album, which a
// search narrows: the one chosen is all the list shows, until 全部专辑.
func (a *app) albumIndexButton(v *plView) {
	panicStub()
}

// indexName names the index of a list's groups: of its albums or artists.
func indexName(v *plView) string {
	if v.sort == sortArtist {
		return "歌手目录"
	}
	return "专辑目录"
}

// indexSearch is what the search of the index finds.
func indexSearch(v *plView) string {
	if v.sort == sortArtist {
		return "搜索歌手"
	}
	return "搜索专辑或歌手"
}

// albumRow is an album in the album index: its cover, name and what it
// holds, checked when it is the one shown.
func (a *app) albumRow(ink paneInk, name, note, cover string, checked, all bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// chooseAlbum opens the album of key, or with "" goes back to all of them
// (ui_album_open.go).
func (a *app) chooseAlbum(v *plView, key string) {
	if key == "" {
		a.closeAlbum()
		return
	}
	a.openAlbum(key, "", ui.Rect{})
}

// winHeight is how tall the window is.
func (a *app) winHeight() float32 {
	panicStub()
	var r0 float32
	return r0
}
