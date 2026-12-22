package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// artistEvents lists what an artist posted, a page at a time.
func (a *app) artistEvents(ref music.Ref, d *artistData) {
	panicStub()
}

// event is a post: who posted it, when, what it says, its pictures and
// what it shares, which opens its page at source.
func (a *app) event(source string, e *music.Event) {
	p := a.pal
	at := func(id string) music.Ref {
		if id == "" {
			return music.Ref{}
		}
		return music.Ref{Source: source, ID: id}
	}
	ui.Column().Style(style.Gap(12), style.Padding(20, 0)).Children(func() {
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			a.cover(e.User.ImageURL, 120, 40, 20)
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(3)).Children(func() {
				ui.Text(e.User.Name).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(time.UnixMilli(e.Time).Format("2006-01-02 15:04")).Style(style.FontSize(12), style.TextColor(p.muted))
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if msg := strings.TrimSpace(e.Text); msg != "" {
			ui.Text(msg).Style(style.FontSize(14), style.LineHeight(1.6))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if e.Forwarded != "" {
			// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(p.hover) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.Forwarded).Style(style.FontSize(13), style.LineHeight(1.5), style.TextColor(p.muted), style.Padding(10, 12), style.Radius(8), style.Background(p.hover))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(e.Pictures) > 0 {
			ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Gap(8), style.MaxWidth(480)).Children(func() {
				for i, pic := range e.Pictures {
					ui.Box().Key(i).Style(style.AspectRatio(1)).Children(func() { a.coverFill(pic, 400, 8) })
				}
			})
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case e.Track != nil:
			// A song has no page: its album's shows it.
			s := e.Track
			a.shared(s.Name, "单曲 · "+s.ArtistNames(), s.Album.ImageURL, route{page: pageAlbum, ref: at(s.Album.ID)})
		case e.Album != nil:
			al := e.Album
			a.shared(al.Name, "专辑 · "+music.Track{Artists: al.Artists}.ArtistNames(), al.ImageURL, route{page: pageAlbum, ref: at(al.ID)})
		case e.Playlist != nil:
			a.shared(e.Playlist.Name, "歌单 · "+e.Playlist.Owner, a.playlistCover(at(e.Playlist.ID), e.Playlist), route{page: pagePlaylist, ref: at(e.Playlist.ID)})
		case e.Artist != nil:
			a.shared(e.Artist.Name, "歌手", e.Artist.ImageURL, route{page: pageArtist, ref: at(e.Artist.ID)})
		case e.Video:
			// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("分享了视频，暂不支持在应用内观看").Style(style.FontSize(12.5), style.TextColor(p.muted))
		}
		// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%s 赞 · %s 评论 · %s 转发", count(e.Likes), count(e.Comments), count(e.Shares)).
			Style(style.FontSize(12), style.TextColor(p.muted))
	})
}

// shared is what an event shares, as a card that opens its page, if it
// has one.
func (a *app) shared(name, sub, pic string, r route) {
	panicStub()
}
