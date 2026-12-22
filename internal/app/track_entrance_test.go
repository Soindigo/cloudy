package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

func entranceTracks(n int, grouped bool) []music.Track {
	tracks := make([]music.Track, n)
	for i := range tracks {
		albumID := int64(1)
		albumName := "Album 01"
		if grouped {
			g := i/3 + 1
			albumID = int64(g)
			albumName = fmt.Sprintf("Album %02d", g)
		}
		tracks[i] = fixtureTrack(int64(i+1), music.Track{Name: fmt.Sprintf("Track %03d", i+1), Duration: 200000, Album: music.Album{ID: fixtureID(albumID), Name: albumName, Thread: "R_AL_3_" + fixtureID(albumID)}, Artists: []music.Artist{{ID: "1", Name: "Artist"}}})
	}
	return tracks
}

// songApp shows a playlist of 40 or 45 songs in a tall window.
func songApp(id int64, grouped bool, n int) (*app, []music.Track) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Smoke = false
	a.settings.BarSpin = false
	a.settings.AlbumGrid = false
	tracks := entranceTracks(n, grouped)
	a.playlists[neteaseRef(id)] = new(fixtureList(music.Playlist{ID: fixtureID(id), Name: "Tall Playlist", Tracks: tracks, TrackCount: len(tracks)}))
	a.route = route{page: pagePlaylist, ref: neteaseRef(id)}
	a.pageDir = 1
	return a, tracks
}

// rowY is where the song named shows.
func rowY(t *testing.T, tt *ui.Tester, name string) float32 {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("no row of %s", name)
	}
	return r.Y
}

// A tall track list comes in row by row, every song visible at first beyond
// 14 (including after an empty async state), and never replays on scroll.
func TestTrackVisibleEntranceLifecycle(t *testing.T) {
	a, tracks := songApp(7, false, 40)
	tt := ui.NewTester(a.view, 1200, 1600)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("active entrance should keep requesting frames")
	}
	first, fifteenth := rowY(t, tt, "Track 001"), rowY(t, tt, "Track 015")
	tt.Advance(1500 * time.Millisecond)
	settledFirst, settled := rowY(t, tt, "Track 001"), rowY(t, tt, "Track 015")
	if first <= settledFirst+1 || fifteenth <= settled+1 {
		t.Fatalf("songs 1 and 15 came at %v and %v, not from under their places %v and %v", first, fifteenth, settledFirst, settled)
	}
	if tt.Animating() {
		t.Fatal("settled list kept requesting frames")
	}
	a.trackList.ScrollTo(30, style.Start)
	tt.Frame()
	a.trackList.ScrollTo(0, style.Start)
	tt.Frame()
	if y := rowY(t, tt, "Track 015"); abs(y-settled) > 0.5 {
		t.Fatalf("scrolling replayed the entrance: song 15 at %v, settled at %v", y, settled)
	}

	// An empty list on a new route must not spend the entrance before the
	// async tracks arrive.
	a.open(route{page: pagePlaylist, ref: neteaseRef(8)})
	a.playlists[neteaseRef(8)] = new(fixtureList(music.Playlist{ID: "8", Name: "Async Playlist"}))
	a.redraw()
	tt.Advance(time.Second)
	a.playlists[neteaseRef(8)].Tracks = tracks
	a.playlists[neteaseRef(8)].TrackCount = len(tracks)
	a.redraw()
	tt.Frame()
	came := rowY(t, tt, "Track 015")
	tt.Advance(1500 * time.Millisecond)
	if y := rowY(t, tt, "Track 015"); came <= y+1 {
		t.Fatalf("songs loaded later did not come in: song 15 at %v, then %v", came, y)
	}
}

// Grouped lists bring in every visible song; ReduceMotion, motion lite and
// going back show the songs in their places at once.
func TestTrackVisibleEntranceGroupsAndOff(t *testing.T) {
	a, tracks := songApp(11, true, 45)
	a.plView = plView{route: a.route, sort: sortAlbum}
	tt := ui.NewTester(a.view, 1200, 1800)
	tt.Frame()
	came := rowY(t, tt, "Track 015")
	tt.Advance(1500 * time.Millisecond)
	if y := rowY(t, tt, "Track 015"); came <= y+1 {
		t.Fatalf("grouped song 15 did not come in: at %v, then %v", came, y)
	}

	// still checks the songs are where they stay as soon as they show.
	still := func(why string) {
		t.Helper()
		a.redraw()
		tt.Frame()
		at := rowY(t, tt, "Track 005")
		tt.Advance(1500 * time.Millisecond)
		if y := rowY(t, tt, "Track 005"); abs(y-at) > 0.5 {
			t.Fatalf("%s should skip the entrance: song 5 at %v, then %v", why, at, y)
		}
	}
	list := func(id int64, name string) {
		a.playlists[neteaseRef(id)] = new(fixtureList(music.Playlist{ID: fixtureID(id), Name: name, Tracks: tracks, TrackCount: len(tracks)}))
		a.open(route{page: pagePlaylist, ref: neteaseRef(id)})
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	list(12, "Still Playlist")
	still("ReduceMotion")
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	a.settings.Motion = "lite"
	list(13, "Lite Playlist")
	still("motionLite")
	// Back navigation skips the entrance even in motionFull.
	a.settings.Motion = "full"
	a.back()
	still("back navigation")
}
