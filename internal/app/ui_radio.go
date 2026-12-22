package app

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// Radios play on without end: the personal FM, in one of its modes, as
// "fm:<mode>", and the heart mode of the liked songs, as "heart".

const heartRadio = "heart"

// The personal feed and heart mode are the account source's Radio; tests
// replace them without signing in to a real account.
var (
	personalFM = func(mode string) (ts []music.Track, err error) {
		err = accountRadio(func(ctx context.Context, r music.Radio) (err error) {
			ts, err = r.FM(ctx, mode)
			return err
		})
		return ts, err
	}
	heartMode = func(song, start, playlist string) (ts []music.Track, err error) {
		err = accountRadio(func(ctx context.Context, r music.Radio) (err error) {
			ts, err = r.HeartMode(ctx, song, start, playlist)
			return err
		})
		return ts, err
	}
)

// accountRadio gives f the account source's Radio, and a while.
func accountRadio(f func(context.Context, music.Radio) error) error {
	r := accountExtensions().Radio
	if r == nil {
		return music.ErrUnsupported
	}
	ctx, cancel := sourceContext()
	defer cancel()
	return f(ctx, r)
}

var fmModes = []struct{ mode, label string }{
	{music.FMDefault, "推荐"},
	{music.FMFamiliar, "熟悉"},
	{music.FMExplore, "探索"},
}

func fmRadio(mode string) string { return "fm:" + mode }

// radioLabel names a radio as the listener knows it.
func radioLabel(name string) string {
	if name == heartRadio {
		return "心动模式"
	}
	if isRoam(name) {
		return "风格漫游 · " + strings.ReplaceAll(strings.TrimPrefix(name, stylePrefix), "|", " · ")
	}
	for _, m := range fmModes {
		if name == fmRadio(m.mode) {
			return "私人 FM · " + m.label
		}
	}
	return "私人 FM"
}

func playable(tracks []music.Track) []music.Track {
	var out []music.Track
	for _, t := range tracks {
		if !t.Unavailable {
			out = append(out, t)
		}
	}
	return out
}

// likedPlaylist returns the listener's liked songs, or none.
func (a *app) likedPlaylist() music.Ref {
	for i := range a.mine {
		if a.mine[i].Fixed {
			return listRef(&a.mine[i])
		}
	}
	return music.Ref{}
}

// radioFeed returns what gives the radio name more tracks: it loads them
// on a goroutine, and gives them to got on the main thread, none if it
// cannot.
func (a *app) radioFeed(name string) func(got func([]music.Track)) {
	return func(got func([]music.Track)) {
		var fetch func() ([]music.Track, error)
		switch {
		case strings.HasPrefix(name, "fm:"):
			mode := strings.TrimPrefix(name, "fm:")
			fetch = func() ([]music.Track, error) { return personalFM(mode) }
		case isRoam(name):
			label := strings.TrimPrefix(name, stylePrefix)
			if a.roam == nil {
				a.roam = &roamer{}
			}
			roam := a.roam
			fetch = func() ([]music.Track, error) { return roam.next(label) }
		case name == heartRadio:
			// More like the last song queued, from the song it began with.
			q, pid := a.pl.Queue(), a.likedPlaylist()
			if len(q) == 0 || pid.IsZero() {
				got(nil)
				return
			}
			start, last := accountTrackID(q[0]), accountTrackID(q[len(q)-1])
			fetch = func() ([]music.Track, error) { return heartMode(last, start, pid.ID) }
		default:
			got(nil)
			return
		}
		go func() {
			// The FM gives a song or three at a time, some of them VIP
			// songs the listener may not play: ask again for those.
			var tracks []music.Track
			for tries := 0; tries < 3 && len(tracks) == 0; tries++ {
				more, err := fetch()
				if err != nil {
					break
				}
				tracks = playable(more)
			}
			a.post(func() { got(tracks) })
		}()
	}
}

// playFM plays the personal FM in the mode chosen, or goes on playing it.
func (a *app) playFM() {
	name := fmRadio(fmModes[a.fmMode].mode)
	if a.pl.Radio() == name {
		if !a.pl.Playing() {
			a.pl.TogglePlay()
		}
		return
	}
	a.startRadio(name, "私人 FM 暂时无法播放，请稍后再试")
}

// startRadio plays the radio name, or says it can't, as failed.
func (a *app) startRadio(name, failed string) {
	req := a.requestRadio(name)
	feed := a.radioFeed(name)
	feed(func(tracks []music.Track) {
		if !a.acceptRadio(req) {
			return
		}
		if len(tracks) == 0 {
			a.toast = failed
			return
		}
		a.pl.PlayRadio(name, tracks, feed)
	})
}

// requestRadio asks for the first songs of the radio name.
func (a *app) requestRadio(name string) playRequest {
	req := a.requestPlay()
	a.radioStarting = name
	return req
}

// cancelRadioStart forgets the radio asked for, if one is.
func (a *app) cancelRadioStart() {
	if a.radioStarting != "" {
		a.requestPlay()
	}
}

func (a *app) acceptRadio(req playRequest) bool {
	if req.gen != a.playGen {
		return false
	}
	a.radioStarting = ""
	return a.acceptPlay(req)
}

// chooseFMMode leaves style roaming, including a pending first response.
func (a *app) chooseFMMode(mode int) {
	a.fmMode = mode
	if a.radioStarting == fmRadio(fmModes[mode].mode) {
		return
	}
	on := a.pl.Radio()
	pending := a.radioStarting != ""
	a.cancelRadioStart()
	if strings.HasPrefix(on, "fm:") || isRoam(on) || pending {
		a.playFM()
	}
}

// exitRadio stops the radio playing, but not the song it plays.
func (a *app) exitRadio() {
	a.cancelRadioStart()
	name := a.pl.Radio()
	if name == "" {
		return
	}
	a.pl.EndRadio()
	label := radioLabel(name)
	switch {
	case isRoam(name):
		label = "风格漫游"
	case name != heartRadio:
		label = "私人 FM"
	}
	a.toast = "已退出" + label
}

// trashFM skips the song playing on the FM, which plays it no more.
func (a *app) trashFM() {
	tr := a.pl.Current()
	if tr == nil {
		return
	}
	id, roaming := accountTrackID(*tr), isRoam(a.pl.Radio())
	a.pl.Next()
	if !roaming && id != "" {
		go accountRadio(func(ctx context.Context, r music.Radio) error { return r.Trash(ctx, id) })
	}
}

// accountTrackID is tr's ID when it is a song of the account's source, the
// radio's, or "".
func accountTrackID(tr music.Track) string {
	if tr.Source != accountSource() {
		return ""
	}
	return tr.ID
}

// startHeartMode plays songs like one the listener likes: the one playing,
// if they like it, or else one of their liked songs at random.
func (a *app) startHeartMode() {
	if a.profile == nil {
		a.showMain()
		a.openLogin()
		return
	}
	pid := a.likedPlaylist()
	if pid.IsZero() {
		a.toast = "喜欢一些歌曲后，即可开启心动模式"
		return
	}
	if a.pl.Radio() == heartRadio {
		a.nowPlaying = true
		return
	}
	var seed *music.Track
	fromPlaying := false
	if cur := a.pl.Current(); cur != nil && a.liked[cur.Ref()] {
		s := *cur
		seed, fromPlaying = &s, true
	}
	liked := a.playlists[pid]
	req := a.requestRadio(heartRadio)
	go func() {
		if seed == nil {
			if liked == nil {
				liked, _ = fetchPlaylist(pid)
			}
			if liked != nil {
				var ok []music.Track
				for _, t := range liked.Tracks {
					if !t.Unavailable {
						ok = append(ok, t)
					}
				}
				if len(ok) > 0 {
					seed = &ok[rand.IntN(len(ok))]
				}
			}
		}
		var more []music.Track
		var err error
		if seed != nil {
			id := seed.ID
			more, err = heartMode(id, id, pid.ID)
		}
		a.post(func() {
			if !a.acceptRadio(req) {
				return
			}
			if seed == nil || err != nil {
				a.toast = "心动模式暂时无法开启，请稍后再试"
				return
			}
			songs := playable(more)
			if fromPlaying && a.pl.Current() != nil && a.pl.Current().Key() == seed.Key() {
				a.pl.RadioFrom(heartRadio, songs, a.radioFeed(heartRadio))
				return
			}
			a.pl.PlayRadio(heartRadio, append([]music.Track{*seed}, songs...), a.radioFeed(heartRadio))
		})
	}()
}

// heartPick reports whether tr, picked in the list the page shows, goes on
// in heart mode rather than ending it: heart mode plays, and the list is
// the liked songs, which heart mode is made of (#235).
func (a *app) heartPick(tr *music.Track) bool {
	return a.pl.Radio() == heartRadio && a.route.page == pagePlaylist &&
		a.isLikedPlaylist(a.route.ref) && tr.Source == music.NetEase && !tr.IsEpisode() && tr.LocalPath == ""
}

// heartFrom plays tr in heart mode, which goes on with songs like it.
func (a *app) heartFrom(tr music.Track) {
	a.cancelRadioStart()
	a.pl.PlayRadio(heartRadio, []music.Track{tr}, a.radioFeed(heartRadio))
}

// fmPage is the personal FM: what it plays, large, over its cover's
// colors, with the FM's own controls, and heart mode below.
func (a *app) fmPage() {
	panicStub()
}

// fmCard shows the song the FM plays, or how to start it.
func (a *app) fmCard() {
	panicStub()
}

// fmCoverKey keeps each queued cover's identity as it moves through the stack.
type fmCoverKey struct {
	id    music.TrackKey
	index int
}

type fmCoverItem struct {
	key   fmCoverKey
	track music.Track
	until time.Time
}

// Keep the departing cover above its successor until it has faded away.
type fmCoverStack struct {
	current fmCoverItem
	leaving []fmCoverItem
}

const fmCoverExit = 340 * time.Millisecond

var fmCoverMove = ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond}}
var fmCoverLeave = ui.Animation{Duration: fmCoverExit, Ease: ui.CubicBezier(0.3, 0, 0.7, 1)}
var fmCoverEnter = ui.Animation{Duration: 420 * time.Millisecond, Delay: 80 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// fmCovers lets the next queued cover come forward as the current one leaves.
func (a *app) fmCovers(tr *music.Track) {
	panicStub()
}

// heartCard starts heart mode: songs like those the listener likes. A card
// as the settings' are, quiet under the FM card, the one banner of the page:
// a heart on a square of the accent, what it does, and its button.
func (a *app) heartCard(p palette) {
	on := a.pl.Radio() == heartRadio
	fill, edge := p.hover, p.hairline
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Padding(18, 22), style.Gap(18), style.Radius(20), style.Align(style.Center), style.Background(fill), style.BorderWidth(0.5), style.BorderColor(edge))
	row.Children(func() {
		// TODO(mygo 1.0): .Background(p.accent.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Width(48), style.Height(48), style.Radius(14), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Background(p.accent.Alpha(0.16)), style.TextColor(p.accent)).Children(func() { ui.Icon(iconHeartFill).Style(style.Width(22), style.Height(22)) })
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(4)).Children(func() {
			ui.Text("从你喜欢的音乐出发").Style(style.FontSize(16), style.FontWeight(700))
			// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("根据你红心过的歌曲，智能推荐风格相似的音乐，与你的喜欢穿插播放").Style(style.FontSize(13), style.TextColor(p.muted), style.LineHeight(1.4))
		})
		if on {
			// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
			pillButton(iconX, "退出心动模式", p.press, p.text).OnClick(func() {
				a.exitRadio()
			})
		}
		label := "开启心动模式"
		switch {
		case a.profile == nil:
			label = "登录后开启"
		case on:
			label = "正在播放"
		case a.radioStarting == heartRadio:
			label = "正在开启…"
		}
		// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
		pillButton(iconHeartFill, label, p.accent, p.onAccent).OnClick(func() {
			a.startHeartMode()
		})
	})
}
