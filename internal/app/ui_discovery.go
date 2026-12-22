package app

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

var playlistFilters = [...]struct {
	label, category string
	quality         bool
}{
	{"推荐", "", false},
	{"精品", "", true},
	{"华语", "华语", false},
	{"R&B", "R&B/Soul", false},
	{"轻音乐", "轻音乐", false},
	{"电子", "电子", false},
	{"学习", "学习", false},
	{"运动", "运动", false},
}

// These ask the account's source for playlists of a category and its
// best; tests replace them.
var (
	categoryPlaylists = func(category string, limit int) ([]music.Playlist, error) {
		return discoverPlaylists(func(ctx context.Context, d music.Discover) ([]music.Playlist, error) {
			return d.Category(ctx, category, limit)
		})
	}
	qualityPlaylists = func(limit int) ([]music.Playlist, error) {
		return discoverPlaylists(func(ctx context.Context, d music.Discover) ([]music.Playlist, error) {
			return d.HighQuality(ctx, limit)
		})
	}
)

type playlistBrowseData struct {
	lists   []music.Playlist
	loading bool
	err     string
}

// playlistFilterMenu keeps all eight destinations on their own line.
func (a *app) playlistFilterMenu() {
	panicStub()
}

func (a *app) choosePlaylistFilter(filter int) {
	a.playlistFilter = filter
	a.loadPlaylistFilter(filter)
}

// loadPlaylistFilter caches each result separately, including an empty result or error.
func (a *app) loadPlaylistFilter(filter int) {
	if filter == 0 || a.filteredPlaylists[filter] != nil {
		return
	}
	data := &playlistBrowseData{loading: true}
	a.filteredPlaylists[filter] = data
	gen := a.accountGen
	pick := playlistFilters[filter]
	go func() {
		var lists []music.Playlist
		var err error
		if pick.quality {
			lists, err = qualityPlaylists(30)
		} else {
			lists, err = categoryPlaylists(pick.category, 30)
		}
		a.post(func() { a.playlistFilterAnswered(gen, filter, data, lists, err) })
	}()
}

func (a *app) playlistFilterAnswered(gen, filter int, data *playlistBrowseData, lists []music.Playlist, err error) {
	if gen != a.accountGen || a.filteredPlaylists[filter] != data {
		return
	}
	data.loading, data.lists = false, lists
	if err != nil {
		data.err = "歌单加载失败，请重试"
	}
}

// recommendedPlaylists changes only the grid below the category menu.
func (a *app) recommendedPlaylists() {
	a.section("推荐歌单")
	a.playlistFilterMenu()
	filter := a.playlistFilter
	lists := a.featured
	if filter == 0 && len(lists) == 0 && a.homeLoading {
		// TODO(mygo 1.0): playlistCardsSkeleton no longer takes a context: give the key to the element it makes with .Key
		a.playlistCardsSkeleton(a.pageShimmer(), a.columns(168)*2, 168, false)
		return
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if filter != 0 {
		a.loadPlaylistFilter(filter)
		data := a.filteredPlaylists[filter]
		if data.loading {
			// TODO(mygo 1.0): playlistCardsSkeleton no longer takes a context: give the key to the element it makes with .Key
			a.playlistCardsSkeleton(a.pageShimmer(), a.columns(168)*2, 168, false)
			return
		}
		if data.err != "" || len(data.lists) == 0 {
			text := data.err
			if text == "" {
				text = "这个分类暂时没有歌单"
			}
			ui.Row().Key("category-status").Style(s.Gap(14), s.Padding(18, 0), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(13), s.TextColor(a.pal.muted))
				// TODO(mygo 1.0): this handler changes a.filteredPlaylists[filter], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("重新加载").Key("retry").OnClick(func() {
					a.filteredPlaylists[filter] = nil
					a.loadPlaylistFilter(filter)
				})
			})
			return
		}
		lists = data.lists
	}
	// TODO(mygo 1.0): .Columns(a.columns(168)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Key(filter).Style(s.Columns(s.Repeat(a.columns(168), s.Fr(1))), s.GapX(20), s.GapY(28)).Children(func() {
		for i := range lists {
			// TODO(mygo 1.0): playlistCard no longer takes a context: give the key to the element it makes with .Key
			a.playlistCard(&lists[i])
		}
	})
}
