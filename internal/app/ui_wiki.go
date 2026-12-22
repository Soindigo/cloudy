package app

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The 百科 pane of Now Playing: what the song's source's wiki says of the
// song playing, as NetEase's app shows it, with the songs and playlists
// like it.

// fetchSongWiki asks the song's source for its wiki; tests replace it.
var fetchSongWiki = func(ref music.Ref) (w *music.SongWiki, err error) {
	ctx, cancel := sourceContext()
	defer cancel()
	return sourceExtensions(ref).SongInfo.Wiki(ctx, ref.ID)
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// wikiState is the wiki of one song, as it loads.
type wikiState struct {
	track   music.Ref
	wiki    *music.SongWiki
	loading bool
	err     string
	scroll  ui.ScrollState
	opening string // the similar song being looked up to play

	introOpen  bool            // 创作信息 shown whole
	artistOpen map[string]bool // the artists whose introductions show whole
}

// wikiShown reports whether tr has a wiki: a song of a source with one.
func wikiShown(tr *music.Track) bool {
	return tr != nil && tr.LocalPath == "" && !tr.IsEpisode() && sourceExtensions(tr.Ref()).SongInfo != nil
}

// wikiFor returns the wiki of tr, loading it the first time.
func (a *app) wikiFor(tr *music.Track) *wikiState {
	ws := &a.more.wiki
	if ref := tr.Ref(); ws.track != ref {
		*ws = wikiState{track: ref}
		a.loadWiki()
	}
	return ws
}

func (a *app) loadWiki() {
	ws := &a.more.wiki
	if ws.loading {
		return
	}
	ref := ws.track
	ws.loading, ws.err = true, ""
	go func() {
		w, err := fetchSongWiki(ref)
		a.post(func() {
			if ws.track != ref {
				return
			}
			ws.loading = false
			if err != nil {
				ws.err = "百科加载失败"
				return
			}
			ws.wiki = w
		})
	}()
}

// playSimilar plays a song the wiki says is like the one playing, once
// its source has said what it is.
func (a *app) playSimilar(s music.WikiSong) {
	ws := &a.more.wiki
	if ws.opening != "" {
		return
	}
	ws.opening = s.ID
	source, req := ws.track.Source, a.requestPlay()
	go func() {
		tracks, err := trackDetails(source, []string{s.ID})
		a.post(func() {
			ws.opening = ""
			if !a.acceptPlay(req) {
				return
			}
			if err != nil || len(tracks) == 0 {
				a.say("wiki", "没能播放「"+s.Name+"」")
				return
			}
			a.pl.PlayNext(tracks[:1])
			a.pl.Next()
		})
	}()
}

func (a *app) wikiPane(tr *music.Track) {
	panicStub()
}

// wikiCoverPx is the size the wiki's cards ask their covers at, whatever
// their width: a size of their own for each width had them load anew, and
// show blank meanwhile, each time the pane changed width (#201).
const wikiCoverPx = 300

// wikiGrid is how many cards go in a row of the wiki pane width wide, and
// how wide each is: those of songs and playlists, a cover and two lines.
// Each is a whole DIP wide, rounded down: the layout puts the cards on whole
// pixels, a fraction wider each, and a row that came out wider than the pane
// wrapped its last card under the others. Dragging the window's edge, the
// cards jumped between that and the rows they were meant to be in (#201).
func wikiGrid(width float32) (int, float32) {
	const gap, pad = 10, 2*12 + 8
	inner := max(200, width-pad)
	cols := max(2, min(6, int((inner+gap)/(130+gap))))
	return cols, float32(math.Floor(float64((inner - gap*float32(cols-1)) / float32(cols))))
}

// wikiTile is a moment of the listener's history, as a small card: what it
// is over what it says.
func wikiTile(l music.WikiLine, width float32) {
	ui.Column().Style(style.Width(width-4), style.Padding(12, 14), style.Gap(4), style.Radius(14), style.Background(white.Alpha(0.07))).Children(func() {
		ui.Text(l.Title).Style(style.FontSize(12), style.TextColor(white.Alpha(0.55)))
		ui.Text(l.Detail).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(white.Alpha(0.9)), style.MaxLines(2))
	})
}

// wikiMore is text cut to lines lines, with 展开 to show it all.
func wikiMore(text string, lines int, open *bool) {
	panicStub()
}

// wikiCredit is a row of the credits table: a part in making the song,
// in a column of its own, and everyone who had it after it, wrapping under
// one another rather than under the part, those with a page as links.
func (a *app) wikiCredit(cr music.WikiCredit, rule bool) {
	panicStub()
}

// wikiAlbum is the album the song is on, as a row that opens it.
func (a *app) wikiAlbum(al music.WikiSong) {
	panicStub()
}

// wikiArtist introduces an artist of the song: who, in what parts, and
// what their page says, cut short until 展开.
func (a *app) wikiArtist(ar music.WikiArtist, ws *wikiState) {
	panicStub()
}

func wikiNote(text string) {
	ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(14)).Children(func() {
		ui.Icon(iconInfo).Style(style.Width(40), style.Height(40), style.TextColor(white.Alpha(0.3)))
		ui.Text(text).Style(style.FontSize(17), style.FontWeight(600), style.TextColor(white.Alpha(0.45)))
	})
}

// wikiFact is a label and its values, the values as chips.
func wikiFact(label string, values []string) {
	ui.Row().Style(style.Padding(8, 12), style.Gap(14), style.Align(style.Start)).Children(func() {
		ui.Text(label).Style(style.FontSize(13), style.TextColor(white.Alpha(0.5)), style.Width(64), style.NoShrink(true), style.Margin(4, 0, 0, 0))
		ui.Row().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Wrap(true), style.Gap(6)).Children(func() {
			for _, v := range values {
				ui.Text(v).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(white.Alpha(0.88)), style.Padding(3, 10), style.Radius(999), style.Background(white.Alpha(0.08)))
			}
		})
	})
}

func wikiLine(title, detail string) {
	ui.Column().Style(style.Padding(8, 12), style.Gap(3)).Children(func() {
		ui.Text(title).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(white.Alpha(0.88)))
		if detail != "" {
			ui.Text(detail).Style(style.FontSize(12.5), style.TextColor(white.Alpha(0.55)))
		}
	})
}

// wikiSong is a song like the one playing, as a card: its cover, name and
// artist; a click plays it next.
func (a *app) wikiSong(s music.WikiSong, opening bool, width float32) {
	panicStub()
}

// wikiVersion is another version of the song, as a small card without a
// cover (NetEase gives none): its name and who sings it.
func (a *app) wikiVersion(s music.WikiSong, opening bool, width float32) {
	panicStub()
}

// wikiPlaylist is a playlist with the song in it, as a card that opens it.
func (a *app) wikiPlaylist(p music.WikiPlaylist, width float32) {
	panicStub()
}

// wikiRef is what id of the wiki's names: of the source of the song the
// wiki is of.
func (a *app) wikiRef(id string) music.Ref {
	return music.Ref{Source: a.more.wiki.track.Source, ID: id}
}
