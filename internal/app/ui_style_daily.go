package app

import (
	"slices"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The day's songs in the styles the listener picked, the official client's
// 风格推荐: a page of the home page's calendar under the daily card, opening a page of the
// songs, whose styles a dialog changes.

// styleState is the day's style songs, and the dialog that picks their
// styles.
type styleState struct {
	songs   music.StyleSongs
	loaded  bool
	loading bool
	err     string

	// The dialog: the categories of styles, the one shown, and the tags
	// picked, all of one category.
	open        bool
	cats        []music.StyleCategory
	catsLoading bool
	catsErr     string
	tab         string
	cat         string
	picked      []string
	saving      bool
	saveErr     string
}

// The account's source's, through variables so tests answer without it.
var (
	dailyStyleSongs = func() (music.StyleSongs, error) {
		d := accountExtensions().Discover
		if d == nil {
			return music.StyleSongs{}, music.ErrUnsupported
		}
		ctx, cancel := sourceContext()
		defer cancel()
		songs, err := d.StyleDaily(ctx)
		if err != nil || songs == nil {
			return music.StyleSongs{}, err
		}
		music.FromSource(accountSource(), songs.Tracks)
		return *songs, nil
	}
	styleCategories = func() ([]music.StyleCategory, error) {
		d := accountExtensions().Discover
		if d == nil {
			return nil, music.ErrUnsupported
		}
		ctx, cancel := sourceContext()
		defer cancel()
		return d.Styles(ctx)
	}
	saveStyleTags = func(category string, tags []string) error {
		d := accountExtensions().Discover
		if d == nil {
			return music.ErrUnsupported
		}
		ctx, cancel := sourceContext()
		defer cancel()
		return d.SaveStyleTags(ctx, category, tags)
	}
)

// loadStyle loads the day's style songs for whoever is signed in.
func (a *app) loadStyle() {
	if a.profile == nil {
		a.style = styleState{}
		return
	}
	if a.style.loading {
		return
	}
	a.style.loading, a.style.err = true, ""
	gen := a.accountGen
	go func() {
		songs, err := dailyStyleSongs()
		a.post(func() {
			if gen != a.accountGen {
				return
			}
			s := &a.style
			s.loading = false
			if err != nil {
				s.err = "风格推荐加载失败"
				return
			}
			songs.Tracks = withPrivileges(songs.Tracks, a.privKnown)
			s.songs, s.loaded = songs, true
		})
	}()
}

// styleNames names the styles picked, as "R&B · 欧美流行".
func styleNames(picked music.StyleCategory) string {
	names := make([]string, 0, len(picked.Tags))
	for _, t := range picked.Tags {
		names = append(names, t.Name)
	}
	return strings.Join(names, " · ")
}

// styleCover is the cover of the style songs: their first song's.
func styleCover(songs []music.Track) string {
	for _, tr := range songs {
		if tr.Album.ImageURL != "" {
			return tr.Album.ImageURL
		}
	}
	return ""
}

// styleCardShown reports whether the home page has the style songs' page.
func (a *app) styleCardShown() bool {
	return a.profile != nil && a.style.loaded && len(a.style.songs.Tracks) > 0
}

// recommendedGrid is the day's playlists picked for the listener, two rows
// of them.
func (a *app) recommendedGrid() {
	cols := a.columns(168)
	// 私人雷达 shows in the radars' section, under this one.
	recs := slices.DeleteFunc(slices.Clone(a.recPlaylists), func(pl music.Playlist) bool { return isRadar(pl.ID) })
	// Two rows of them, and all NetEase picked unfolded: 20 a day, the
	// radars among them.
	open := a.recOpen
	ui.Row().Key("daily-head").Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(10), mygostyle.Margin(34, 0, 14, 0)).Children(func() {
		ui.Text("今日为你推荐").Style(mygostyle.FontSize(19), mygostyle.FontWeight(700), mygostyle.LetterSpacing(-0.3))
		ui.Box().Style(mygostyle.Grow(1))
		if len(recs) > cols*2 && a.foldButton(open, len(recs)) {
			a.recOpen = !open
		}
	})
	grid := func() ui.Element {
		// TODO(mygo 1.0): .Columns(cols) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(cols, mygostyle.Fr(1))), mygostyle.GapX(20), mygostyle.GapY(28))
	}
	a.foldGrid("daily", open, len(recs), cols*2, 28, grid, func(i int) {
		// TODO(mygo 1.0): playlistCard no longer takes a context: give the key to the element it makes with .Key
		a.playlistCard(&recs[i])
	})
}

// The style page's measures, beside the daily card's.
const (
	styleFan      = 150 // its first cover, the others a little smaller
	styleFanWidth = 280 // the room they fan out in
)

// styleCard is the style songs' page of the home page's calendar, laid out
// as the daily card is, in the colors of their first cover: the styles, a
// button that plays the songs and one that changes the styles; on wide
// pages the first songs, each of which plays from there; at the right
// their first three covers, fanned, spreading under the pointer. The rest
// of it opens their page. Lying under another page (back), it keeps still
// and takes no pointer.
func (a *app) styleCard(back bool) {
	panicStub()
}

// styleFanned is the style songs' first three covers, the first in front,
// the next two behind it at either side; fanned, they spread and the first
// shows a button that plays. It returns where the first is.
func (a *app) styleFanned(songs []music.Track, fanned bool, play func()) ui.Rect {
	panicStub()
	var r0 ui.Rect
	return r0
}

// drawStyleBackdrop paints the style card in r, as the daily card is
// painted: a gradient of the cover's colors with the cover blurred faintly
// through it, deeper at the right, where its songs are, and a glow behind
// the cover, if glows, whose middle is at cx, cy, brighter and wider as lit
// goes to 1; and, as sweep goes from 0 to 1, a sheen crossing it.
func drawStyleBackdrop(p *ui.Painter, r ui.Rect, blurred *ui.Bitmap, deep, rich, glow mygostyle.Color, glows bool, cx, cy, lit, sweep float32) {
	const angle = 90
	p.Clip(r, dailyRadius, func() {
		p.FillGradient(r, ui.LinearGradient{Angle: angle + 10, Oklab: true, Stops: []ui.GradientStop{
			{Color: rich, At: 0}, {Color: deep, At: 0.8},
		}}, 0)
		if blurred != nil {
			p.ImageRegion(blurred, ui.Rect{W: 48, H: 48}, coverRect(r, 48, 48), ui.ImageOptions{Tint: white.Alpha(0.1)})
		}
		p.FillGradient(r, ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{Color: deep.Alpha(0), At: 0.25}, {Color: deep.Alpha(0.8), At: 1},
		}}, 0)
		if glows {
			g := 50 + 20*lit
			p.Shadow(ui.Rect{X: cx - g, Y: cy - g, W: 2 * g, H: 2 * g}, g, 0, 0, 120+40*lit, 30, glow.Alpha(0.3+0.18*lit))
		}
		// Light from above, as the pointer comes.
		p.Shadow(ui.Rect{X: r.X + r.W*0.3, Y: r.Y - 80, W: r.W * 0.4, H: 40}, 20, 0, 0, 120, 0, white.Alpha(0.1*lit))
		if sweep > 0 && sweep < 1 {
			at := -0.25 + 1.5*sweep
			p.FillGradient(r, ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
				{Color: white.Alpha(0), At: clamp01(at - 0.12)},
				{Color: white.Alpha(0.13 * (1 - sweep*0.5)), At: clamp01(at)},
				{Color: white.Alpha(0), At: clamp01(at + 0.12)},
			}}, 0)
		}
	})
	p.Border(r, white.Alpha(0.1+0.1*lit), 1, dailyRadius)
}

// stylePage is the day's songs in the styles picked, with a button that
// changes those.
func (a *app) stylePage() {
	panicStub()
}

// openStylePicker opens the dialog on the styles picked, loading what can
// be picked if it has not.
func (a *app) openStylePicker() {
	s := &a.style
	s.open, s.saveErr = true, ""
	s.cat = s.songs.Picked.ID
	s.picked = s.picked[:0]
	for _, t := range s.songs.Picked.Tags {
		s.picked = append(s.picked, t.ID)
	}
	s.tab = s.cat
	if len(s.cats) > 0 || s.catsLoading {
		a.styleTabFallback()
		return
	}
	s.catsLoading, s.catsErr = true, ""
	gen := a.accountGen
	go func() {
		cats, err := styleCategories()
		a.post(func() {
			if gen != a.accountGen {
				return
			}
			s.catsLoading = false
			if err != nil || len(cats) == 0 {
				s.catsErr = "风格列表加载失败"
				return
			}
			s.cats = cats
			a.styleTabFallback()
		})
	}()
}

// styleTabFallback shows the first category if the one picked in isn't
// one there is.
func (a *app) styleTabFallback() {
	s := &a.style
	if len(s.cats) > 0 && !slices.ContainsFunc(s.cats, func(cat music.StyleCategory) bool { return cat.ID == s.tab }) {
		s.tab = s.cats[0].ID
	}
}

// pickStyle picks tag of category cat, or unpicks it. Tags are picked in
// one category: one of another starts the picking again.
func (a *app) pickStyle(cat, tag string) {
	s := &a.style
	if s.cat != cat {
		s.cat, s.picked = cat, []string{tag}
		return
	}
	if i := slices.Index(s.picked, tag); i >= 0 {
		s.picked = slices.Delete(s.picked, i, i+1)
		return
	}
	s.picked = append(s.picked, tag)
}

// saveStyles keeps the styles picked with the account, and loads the songs
// in them.
func (a *app) saveStyles() {
	s := &a.style
	if s.saving || len(s.picked) == 0 {
		return
	}
	s.saving, s.saveErr = true, ""
	cat, tags := s.cat, slices.Clone(s.picked)
	gen := a.accountGen
	go func() {
		err := saveStyleTags(cat, tags)
		var songs music.StyleSongs
		if err == nil {
			songs, err = dailyStyleSongs()
		}
		a.post(func() {
			if gen != a.accountGen {
				return
			}
			s.saving = false
			if err != nil {
				s.saveErr = "保存失败，请稍后再试"
				return
			}
			songs.Tracks = withPrivileges(songs.Tracks, a.privKnown)
			s.songs, s.loaded, s.open = songs, true, false
		})
	}()
}

// stylePickerDialog picks the styles of the style songs: a tab for each
// category, its tags under it.
func (a *app) stylePickerDialog() {
	panicStub()
}

// pickedIn says how many tags of category cat are picked.
func (a *app) pickedIn(cat string) int {
	if a.style.cat != cat {
		return 0
	}
	return len(a.style.picked)
}
