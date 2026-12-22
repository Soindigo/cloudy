package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// albumDetail loads an album from its source; tests replace it.
var albumDetail = sourceAlbum

// albumData is what the app has of an album.
type albumData struct {
	album   *music.AlbumPage
	loading bool
	err     string
	// counts are how many saved it and the like; countsRev counts the
	// listener saving it or not since, for numbers from before to go.
	counts    music.Counts
	counting  bool
	countsRev int
}

func (a *app) loadAlbum(ref music.Ref) {
	d := a.albums[ref]
	if d == nil {
		d = &albumData{}
		a.albums[ref] = d
	}
	if d.album != nil || d.loading {
		return
	}
	d.loading, d.err = true, ""
	go func() {
		al, err := albumDetail(ref)
		a.post(func() {
			d.loading = false
			if err != nil {
				d.err = "专辑加载失败"
				return
			}
			d.album = al
		})
	}()
}

func (a *app) albumPage() {
	panicStub()
}

func (a *app) albumHeader(d *albumData) {
	panicStub()
}

// albumGrid shows albums of source as cards, each opening its page.
func (a *app) albumGrid(source string, albums []music.Album) {
	panicStub()
}

// albumCard is an album's cover, lifting under the pointer, over its name
// and the year it came out. It returns the card, for a menu of its own.
// al is of the account's source, as the listener's saved albums are.
func (a *app) albumCard(al *music.Album) ui.Element {
	return a.albumTile(accountRef(al.ID), al.Name, al.ImageURL, albumArtists(al), al.ReleasedAt, al.Explicit)
}

func (a *app) albumTile(ref music.Ref, name, image, artists string, released int64, explicit bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// How far an album's songs are downloaded, for its 下载 button.
const (
	albumNotDownloaded = iota
	albumDownloading   // the rest wait in the download queue
	albumDownloaded    // every song that may download is on the disk
)

// albumDownloadState says how far the album's songs are downloaded, by the
// index the player keeps (no disk read each frame).
func (a *app) albumDownloadState(tracks []music.Track) int {
	files, _ := a.dl.files.Load().(map[music.Ref]string)
	may, have, pending := 0, 0, 0
	for i := range tracks {
		tr := &tracks[i]
		if tr.IsEpisode() || tr.Unavailable {
			continue
		}
		may++
		switch {
		case files[tr.Ref()] != "":
			have++
		case a.downloadPending(tr.Ref()):
			pending++
		}
	}
	switch {
	case may == 0 || have+pending < may:
		return albumNotDownloaded
	case pending > 0:
		return albumDownloading
	}
	return albumDownloaded
}

// confirmAlbumDownload asks before queueing the album's songs not
// downloaded yet. The album's own cover and name go with songs the album's
// answer left without them, for their tags.
func (a *app) confirmAlbumDownload(page *music.AlbumPage) {
	al := page.Album
	tracks := slices.Clone(page.Tracks)
	for i := range tracks {
		if tracks[i].Album.ImageURL == "" {
			tracks[i].Album.ImageURL = al.ImageURL
		}
		if tracks[i].Album.Name == "" {
			tracks[i].Album.Name = al.Name
		}
		if tracks[i].Album.ID == "" {
			tracks[i].Album.ID = al.ID
		}
	}
	a.confirmDownload(tracks, al.Name)
}
