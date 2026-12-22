package app

import (
	"context"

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
	panicStub()
}
