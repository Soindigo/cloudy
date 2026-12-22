package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The listener's own page is where they keep what they keep: the playlists
// they made and saved, the albums they saved, the artists they follow and
// the podcasts they subscribe to. Each kind shows a row, and the rest as
// it is opened, for there may be hundreds; a search over the page finds in
// all of them at once, the albums by their artists too. The sidebar lists
// the first few of its groups, and opens the page for the rest.

// TODO(mygo 1.0): ui.Element is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// mineView is the search on the listener's page and the kinds opened on
// it, kept while it is away.
type mineView struct {
	query       string
	box         ui.Element
	open        map[string]bool // by the key of the kind
	locateSaved bool            // reveal the saved playlist section once
	// only is the kind the page is narrowed to, of mineFilters: 0 for all.
	only int
}

// mineFilters are the kinds the page may be narrowed to, the podcasts
// showing only among all.
var mineFilters = []string{"全部", "歌单", "专辑", "歌手"}

const (
	onlyAll = iota
	onlyPlaylists
	onlyAlbums
	onlyArtists
)

// shown reports whether the page shows kind, as it is narrowed.
func (v *mineView) shown(kind string) bool {
	switch v.only {
	case onlyPlaylists:
		return kind == mineMade || kind == mineSaved
	case onlyAlbums:
		return kind == mineAlbums
	case onlyArtists:
		return kind == mineArtists
	}
	return true
}

// The kinds the page lists, by the keys their opening is kept under.
const (
	mineMade     = "made"
	mineSaved    = "saved"
	mineAlbums   = "albums"
	minePodcasts = "podcasts"
	mineArtists  = "artists"
)

// playlistSorts are the orders the page may list playlists in.
var playlistSorts = []struct{ id, label string }{
	{"", "默认顺序"},
	{"name", "按名称"},
	{"songs", "按歌曲数"},
}

// sidebarShown is how many of each group the sidebar lists, unless it is
// set to list all of them.
const sidebarShown = 8

// mineOnly is the filter that narrows the listener's page to kind, or
// onlyAll for a kind that shows only among all.
func mineOnly(kind string) int {
	switch kind {
	case mineMade, mineSaved:
		return onlyPlaylists
	case mineAlbums:
		return onlyAlbums
	case mineArtists:
		return onlyArtists
	}
	return onlyAll
}

// openMine opens the listener's page narrowed to kind, as from the sidebar
// for the rest of a group. It also marks kind open so switching the filter
// back to all keeps it expanded.
func (a *app) openMine(kind string) {
	panicStub()
}

// sideShown is how many of n rows the sidebar lists.
func (a *app) sideShown(n int) int {
	if a.settings.SidebarAll {
		return n
	}
	return min(n, sidebarShown)
}

// sideMore is the sidebar's row under a group it lists only the first few
// of, to the listener's page with them all.
func (a *app) sideMore(n int, kind string) {
	label := fmt.Sprintf("查看全部 %d 个", n)
	if kind == mineAlbums {
		label = fmt.Sprintf("查看全部 %d 张", n)
	}
	a.sideMoreButton("more", label, label, iconForward).OnClick(func() {
		a.openMine(kind)
	})
}

func (a *app) sideMoreButton(key, label, words string, icon *ui.SVG) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// mineQuery is what a search matches, in lower case.
func mineQuery(q string) string {
	return strings.ToLower(strings.TrimSpace(q))
}

// filterPlaylists returns the playlists whose name or creator has q in it.
func filterPlaylists(lists []music.Playlist, q string) []music.Playlist {
	if q == "" {
		return lists
	}
	var out []music.Playlist
	for _, pl := range lists {
		if strings.Contains(strings.ToLower(pl.Name), q) || strings.Contains(strings.ToLower(pl.Owner), q) {
			out = append(out, pl)
		}
	}
	return out
}

// sortPlaylists returns the playlists in the order by, the liked songs
// first whatever it is, as NetEase lists them.
func sortPlaylists(lists []music.Playlist, by string) []music.Playlist {
	if by == "" {
		return lists
	}
	out := slices.Clone(lists)
	slices.SortStableFunc(out, func(x, y music.Playlist) int {
		if lx, ly := x.Fixed, y.Fixed; lx != ly {
			if lx {
				return -1
			}
			return 1
		}
		if by == "songs" {
			return y.TrackCount - x.TrackCount
		}
		return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}

// filterAlbums returns the albums q is in: those of an artist it is in
// first, as one searching an artist looks for theirs, then those by their
// own name, each in the order they come.
func filterAlbums(albums []music.Album, q string) []music.Album {
	if q == "" {
		return albums
	}
	var byArtist, byName []music.Album
	for _, al := range albums {
		switch {
		case slices.ContainsFunc(al.Artists, func(ar music.Artist) bool { return strings.Contains(strings.ToLower(ar.Name), q) }):
			byArtist = append(byArtist, al)
		case strings.Contains(strings.ToLower(al.Name), q):
			byName = append(byName, al)
		}
	}
	return append(byArtist, byName...)
}

// filterArtists returns the artists whose name, or a name they go by, has
// q in it.
func filterArtists(artists []music.Artist, q string) []music.Artist {
	if q == "" {
		return artists
	}
	var out []music.Artist
	for _, ar := range artists {
		names := append([]string{ar.Name, ar.Trans}, ar.Alias...)
		if slices.ContainsFunc(names, func(n string) bool { return n != "" && strings.Contains(strings.ToLower(n), q) }) {
			out = append(out, ar)
		}
	}
	return out
}

// filterPodcasts returns the podcasts whose name or host has q in it.
func filterPodcasts(pods []music.Show, q string) []music.Show {
	if q == "" {
		return pods
	}
	var out []music.Show
	for _, pod := range pods {
		if strings.Contains(strings.ToLower(pod.Name), q) || strings.Contains(strings.ToLower(pod.Publisher), q) {
			out = append(out, pod)
		}
	}
	return out
}

// mineSearch is the search over the listener's page, under who they are.
func (a *app) mineSearch() {
	panicStub()
}

// mineField is the search field over the listener's page, saying what it
// finds in the kind the page is narrowed to.
func (a *app) mineField() {
	panicStub()
}

// foldHead is the title of a kind on the page, with how many there are, a
// control of their order if order is set, and the button that shows those
// past the first row, or hides them again. It reports whether they show:
// all do while the page is searched.
func (a *app) foldHead(kind, title string, n, perRow int, order func()) bool {
	p := a.pal
	v := &a.mineView
	// Searched or narrowed to it, a kind shows all it has.
	searching := mineQuery(v.query) != "" || v.only != onlyAll
	open := searching || v.open[kind]
	ui.Row().Key("head-"+kind).Style(style.Align(style.Center), style.Gap(10), style.Margin(34, 0, 14, 0)).Children(func() {
		ui.Text(title).Style(style.FontSize(19), style.FontWeight(700), style.LetterSpacing(-0.3))
		// TODO(mygo 1.0): .TextColor(p.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(fmt.Sprint(n)).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(p.faint), style.Margin(3, 0, 0, 0))
		ui.Box().Style(style.Grow(1))
		if order != nil && n > 1 {
			order()
		}
		if searching || n <= perRow {
			return
		}
		if a.foldButton(open, n) {
			if v.open == nil {
				v.open = map[string]bool{}
			}
			v.open[kind] = !open
		}
	})
	return open
}

// foldGrid lays n things out as grid does, the first row of them, and the
// rest under it while open, opening and closing as the sidebar's groups do.
func (a *app) foldGrid(kind string, open bool, n, perRow int, gapY float32, grid func() ui.Element, item func(i int)) {
	panicStub()
}

// playlistOrder is the control of how the page lists playlists.
func (a *app) playlistOrder() {
	label := playlistSorts[0].label
	var acts []menuAction
	for _, s := range playlistSorts {
		id := s.id
		if id == a.settings.PlaylistSort {
			label = s.label
		}
		acts = append(acts, menuAction{label: s.label, checked: id == a.settings.PlaylistSort, do: func() {
			a.settings.PlaylistSort = id
			a.changed()
		}})
	}
	a.orderChip(label, [][]menuAction{acts})
}

// albumOrder is the control of how the page lists albums, which the
// sidebar keeps to too.
func (a *app) albumOrder() {
	label := albumSorts[0].label
	for _, s := range albumSorts {
		if s.id == a.albumSort() {
			label = s.label
		}
	}
	a.orderChip(label, a.albumSortMenu())
}

// orderChip is the button of an order, which opens the menu of the others.
func (a *app) orderChip(label string, menu [][]menuAction) {
	panicStub()
}

// minePage is the part of the listener's own page under who they are.
func (a *app) minePage(d *userData) {
	panicStub()
}

// minePlaylistCard is a playlist on the listener's page, with the menu the
// sidebar has for it.
func (a *app) minePlaylistCard(pl *music.Playlist, mine bool) {
	sub := fmt.Sprintf("%d 首", pl.TrackCount)
	if !mine && pl.Owner != "" {
		sub = pl.Owner + " · " + sub
	}
	ref := listRef(pl)
	// TODO(mygo 1.0): coverCardOf no longer takes a context: give the key to the element it makes with .Key
	card, clicked := a.coverCardOf(pl.Name, a.playlistCover(ref, pl), pl.PlayCount, sub, func() { a.loadPlaylist(ref, true) })
	switch {
	case mine && !pl.Fixed:
		a.contextMenu(card, false, func() [][]menuAction { return a.playlistMenu(pl) }, a.playlistDetailsHead(ref, pl))
	case !mine:
		a.contextMenu(card, false, func() [][]menuAction {
			return [][]menuAction{{{label: "取消收藏", icon: iconX, do: func() { a.toggleSaved(ref, *pl) }}, a.shareAction(pl)}}
		}, a.playlistDetailsHead(ref, pl))
	}
	if clicked {
		a.open(route{page: pagePlaylist, ref: ref})
	}
}

// artistCard is an artist's round photo over their name, opening their page.
// ar is of the account's source, as those the listener follows are.
func (a *app) artistCard(ar *music.Artist) {
	a.artistTile(accountRef(ar.ID), ar.Name, ar.ImageURL)
}
