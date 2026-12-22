package app

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/recognition"
	"github.com/nya-owo/cloudy/internal/store"
	"github.com/nya-owo/cloudy/internal/store/legacy"
)

// The songs recognized (听歌识曲) are kept in recognized.json in the user
// data directory, the latest first, each once. What was heard is not.

// recognizedLimit is how many are kept.
const recognizedLimit = 50

// recognizedSongs is the songs recognized, and how the dialog shows them.
type recognizedSongs struct {
	loaded bool
	songs  []playedSong
	// list is the songs as the dialog shows them, with what NetEase said
	// since of those that looked unplayable; made again as either changes.
	list []music.Track
	open bool // shown in the dialog, in place of listening
	// sure is the 清空记录 button asked again, its next click clearing.
	sure bool
}

// recognizedPath is where the songs recognized are kept; tests replace it.
var recognizedPath = func() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "recognized.json"), nil
}

// loadRecognized reads the songs recognized, once.
func (a *app) loadRecognized() {
	r := &a.recognized
	if r.loaded {
		return
	}
	r.loaded = true
	path, err := recognizedPath()
	if err != nil {
		return
	}
	r.songs = readPlayed(path)
}

// rememberRecognized adds a song recognized at at, if the file can hold it.
func (a *app) rememberRecognized(t music.Track, at time.Time) {
	if !legacy.Storable(t) && !canSaveTrack(recognizedPath) {
		return
	}
	a.loadRecognized()
	songs := addPlayed(a.recognized.songs, t, at)
	a.recognized.songs = songs[:min(len(songs), recognizedLimit)]
	a.recognized.list = nil
	a.saveRecognized()
}

// clearRecognized forgets the songs recognized.
func (a *app) clearRecognized() {
	a.recognized.songs, a.recognized.loaded = nil, true
	a.recognized.list = nil
	a.saveRecognized()
}

// recognizedWrites keeps the file to the latest list written, as
// historyWrites does.
var (
	recognizedWrites struct {
		sync.Mutex
		last int64
	}
	recognizedGen atomic.Int64
)

// saveRecognized writes the songs recognized, off the main thread.
func (a *app) saveRecognized() {
	current, old := playedRecords(a.recognized.songs)
	path, err := recognizedPath()
	if err != nil {
		return
	}
	gen := recognizedGen.Add(1)
	go func() {
		w := &recognizedWrites
		w.Lock()
		defer w.Unlock()
		if gen <= w.last {
			return
		}
		if store.Save(path, current, old) == nil {
			w.last = gen
		}
	}()
}

// recognizedList is the songs recognized, in the dialog.
func (a *app) recognizedList(ink paneInk) {
	c := ui.Current()
	a.loadRecognized()
	songs := a.recognized.songs
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(songs) == 0 {
		ui.Column().Key("no-records").Style(s.Padding(4, 28, 4, 28), s.MinHeight(72), s.Justify(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("还没有识曲记录：认出来的歌会出现在这里").Style(s.FontSize(13), s.TextColor(ink.muted))
		})
		return
	}
	if a.recognized.list == nil {
		list := make([]music.Track, len(songs))
		for i := range songs {
			list[i] = songs[i].Track.Track
		}
		a.recognized.list = withPrivileges(list, a.privKnown)
	}
	tracks := a.recognized.list
	a.recheckPlayable(tracks, true, nil)
	// TODO(mygo 1.0): .MaxHeight(max(a.winHeight()-300, 150)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.ScrollView().Key("records").Style(s.MaxHeight(max(a.winHeight()-300, 150)), s.Padding(4, 28, 4, 28), s.Gap(8)).Children(func() {
		for i := range tracks {
			when := commentTime(time.UnixMilli(songs[i].At), c.Now())
			a.recognizedRow(i, recognition.Result{Track: tracks[i]}, when, ink)
		}
	})
}

// recognizedFooter is the foot of the dialog as it shows the songs recognized.
func (a *app) recognizedFooter(ink paneInk) {
	panicStub()
}

// footText is a word in a dialog's foot that is pressed, with no capsule.
func (a *app) footText(label string, color s.Color, ink paneInk) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}
