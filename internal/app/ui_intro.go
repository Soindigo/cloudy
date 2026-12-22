package app

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The introduction of an artist, an album, a playlist or a podcast shows
// two lines in its page's header; a click on them shows all of it in a
// dialog, its paragraphs as they were written. An artist's has more than
// its page says, which the dialog asks their source for, where it has
// SongInfo.

var fetchArtistIntro = sourceArtistIntro

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// introView is the dialog of an introduction.
type introView struct {
	open     bool
	title    string
	text     string
	artist   music.Ref // whose whole introduction to ask for, if an artist's
	loading  bool
	sections []music.IntroSection
	err      string
	scroll   ui.ScrollState
}

// introLine is the two lines of an introduction in a page's header, which
// open the whole of it. artist is the artist, for theirs.
func (a *app) introLine(title, text string, artist music.Ref) {
	panicStub()
}

func (a *app) openIntro(title, text string, artist music.Ref) {
	v := &a.more.intro
	*v = introView{open: true, title: title, text: text, artist: artist}
	if artist.IsZero() || sourceExtensions(artist).SongInfo == nil {
		return
	}
	if got, ok := a.more.introCache[artist]; ok {
		v.useArtistIntro(got)
		return
	}
	v.loading = true
	go func() {
		var got artistIntro
		intro, err := fetchArtistIntro(artist)
		if err == nil {
			got.brief, got.sections = intro.Brief, intro.Sections
		}
		a.post(func() {
			if v.artist != artist {
				return
			}
			v.loading = false
			if err != nil {
				v.err = "完整介绍加载失败"
				return
			}
			if a.more.introCache == nil {
				a.more.introCache = map[music.Ref]artistIntro{}
			}
			a.more.introCache[artist] = got
			v.useArtistIntro(got)
		})
	}()
}

// artistIntro is an artist's whole introduction, as their source gave it.
type artistIntro struct {
	brief    string
	sections []music.IntroSection
}

func (v *introView) useArtistIntro(got artistIntro) {
	if len([]rune(got.brief)) > len([]rune(v.text)) {
		v.text = got.brief
	}
	v.sections = got.sections
}

// introDialog shows a whole introduction.
func (a *app) introDialog() {
	panicStub()
}

// introText is paragraphs, as they were written.
func introText(text string, ink paneInk) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		for i, para := range strings.Split(text, "\n") {
			if para = strings.TrimSpace(para); para != "" {
				// TODO(mygo 1.0): .TextColor(ink.text.Alpha(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(para).Key(i).Style(style.FontSize(14), style.LineHeight(1.65), style.TextColor(ink.text.Alpha(0.86))).Selectable()
			}
		}
	})
}
