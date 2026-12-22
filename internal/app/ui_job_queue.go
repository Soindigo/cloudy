package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The windows over the download queue and the upload list are one window,
// with each queue's own words: what runs, what waits, what failed, and which
// of those the listener chose.

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// queueWindow is the state of one queue's window.
type queueWindow struct {
	open     bool
	selected map[string]bool // by the queue's key
	list     trackListAt
}

// queueEntry is one row of a queue's window.
type queueEntry struct {
	key    string
	title  string
	sub    string // the artist, or what stands for one
	cover  string // the cover's address, none for a note
	active bool
	done   int64
	size   int64
	pos    int    // 1 for the first waiting song
	failed string // why it failed, for a song that did
}

// queueSpec is what tells the two windows apart.
type queueSpec struct {
	id           string // the dialog's key
	keys         string // the prefix of its buttons' keys
	title        string // 下载队列, 上传列表
	verb         string // 下载, 上传
	noun         string // 队列, 列表
	icon         *ui.SVG
	cancelChosen string
	preparing    bool // a job that sent nothing yet is shown as being prepared

	add      func() // the button to queue more, if the window has one
	retry    func(key string)
	retryAll func()
	remove   func(key string)
	cancel   func() // the chosen ones
	clear    func()
}

func (w *queueWindow) reset() {
	*w = queueWindow{open: true, selected: map[string]bool{}}
}

func (w *queueWindow) chosen(entries []queueEntry) int {
	n := 0
	for _, e := range entries {
		if w.selected[e.key] {
			n++
		}
	}
	return n
}

func (w *queueWindow) all(entries []queueEntry) bool {
	return len(entries) > 0 && w.chosen(entries) == len(entries)
}

func (w *queueWindow) toggle(key string) {
	if w.selected[key] {
		delete(w.selected, key)
	} else {
		w.selected[key] = true
	}
}

func (w *queueWindow) selectAll(entries []queueEntry) {
	all := w.all(entries)
	w.selected = make(map[string]bool, len(entries))
	if !all {
		for _, e := range entries {
			w.selected[e.key] = true
		}
	}
}

// queueEntries lists q as its window shows it: the job running, those
// waiting, then those that failed.
func queueEntries[T any, K jobKey[T]](q *jobQueue[T, K], show func(T) queueEntry) []queueEntry {
	var out []queueEntry
	entry := func(it T) queueEntry {
		e := show(it)
		e.key = q.key(it)
		return e
	}
	if it, ok := q.current(); ok {
		e := entry(it)
		e.active, e.done, e.size = true, q.done, q.size
		out = append(out, e)
	}
	for i, it := range q.waiting {
		e := entry(it)
		e.pos = i + 1
		out = append(out, e)
	}
	for _, f := range q.failed {
		e := entry(f.item)
		e.failed = f.reason
		out = append(out, e)
	}
	return out
}

// dropChosen takes the songs chosen in w out of q, stops the running one if
// it was chosen, and says how many went.
func dropChosen[T any, K jobKey[T]](q *jobQueue[T, K], w *queueWindow, stop func()) int {
	n, running := q.drop(w.selected)
	if running {
		n++
		stop()
	}
	w.selected = map[string]bool{}
	return n
}

// The download queue.

func (a *app) downloadQueueCount() int { return a.dl.queue.count() }

func (a *app) openDownloadQueue() {
	a.dl.view.reset()
	a.redraw()
}

func (a *app) downloadQueueEntries() []queueEntry {
	return queueEntries(&a.dl.queue, func(tr music.Track) queueEntry {
		return queueEntry{title: tr.Name, sub: tr.ArtistNames(), cover: tr.Album.ImageURL}
	})
}

// cancelSelectedDownloads takes the chosen songs out of the queue, cancels
// the one downloading if it was chosen, and forgets the chosen ones that
// failed.
func (a *app) cancelSelectedDownloads() {
	if len(a.dl.view.selected) == 0 {
		return
	}
	if n := dropChosen(&a.dl.queue, &a.dl.view, a.cancelDownload); n > 0 {
		a.toast = fmt.Sprintf("已取消 %d 项下载", n)
	}
	a.saveDownloadQueue()
	a.redraw()
}

func (a *app) clearDownloadQueue() {
	a.dl.view.selected = map[string]bool{}
	if a.dl.queue.clear() {
		a.cancelDownload()
	}
	a.toast = "已清空下载队列"
	a.saveDownloadQueue()
	a.redraw()
}

// removeDownload takes one song, by its songKey, out of the queue,
// cancels it while it is the one downloading, or forgets it once it failed.
func (a *app) removeDownload(key string) {
	delete(a.dl.view.selected, key)
	tr, how := a.dl.queue.remove(key)
	switch how {
	case wasRunning:
		a.cancelDownload()
		return
	case wasWaiting:
		a.toast = "已从下载队列移除：" + tr.Name
	}
	a.saveDownloadQueue()
	a.redraw()
}

// downloadQueueDialog is the queue's own window.
func (a *app) downloadQueueDialog() {
	a.queueDialog(&a.dl.view, a.downloadQueueEntries(), len(a.dl.queue.waiting), len(a.dl.queue.failed), queueSpec{
		id: "download-queue", keys: "dq", title: "下载队列", verb: "下载", noun: "队列",
		icon: iconDownload, cancelChosen: "取消所选下载",
		retry:    func(key string) { a.retryDownloads(key) },
		retryAll: func() { a.retryDownloads() },
		remove:   a.removeDownload,
		cancel:   a.cancelSelectedDownloads,
		clear:    a.clearDownloadQueue,
	})
}

// The upload list.

// uploadQueueCount is the songs going up, waiting, and failed.
func (a *app) uploadQueueCount() int {
	return a.up.queue.count() + len(a.up.queue.failed)
}

func (a *app) openUploadQueue() {
	a.up.view.reset()
	a.redraw()
}

func (a *app) uploadQueueEntries() []queueEntry {
	return queueEntries(&a.up.queue, func(u cloudUpload) queueEntry {
		sub := u.Artist
		if sub == "" {
			sub = sizeText(u.Size)
		}
		return queueEntry{title: u.name(), sub: sub}
	})
}

// cancelSelectedUploads takes the chosen songs out of the queue, cancels the
// one going up if it was chosen, and forgets the chosen ones that failed.
func (a *app) cancelSelectedUploads() {
	if len(a.up.view.selected) == 0 {
		return
	}
	if n := dropChosen(&a.up.queue, &a.up.view, a.cancelUpload); n > 0 {
		a.toast = fmt.Sprintf("已取消 %d 项上传", n)
	}
	a.saveUploadQueue()
	a.redraw()
}

func (a *app) clearUploadQueue() {
	a.up.view.selected = map[string]bool{}
	if a.up.queue.clear() {
		a.cancelUpload()
	}
	a.toast = "已清空上传列表"
	a.saveUploadQueue()
	a.redraw()
}

// removeUpload takes the song of key, its uploadKey, out of the queue,
// cancels it while it goes up, or forgets it once it failed.
func (a *app) removeUpload(key string) {
	delete(a.up.view.selected, key)
	u, how := a.up.queue.remove(key)
	switch how {
	case wasRunning:
		a.cancelUpload()
		return
	case wasWaiting:
		a.toast = "已从上传列表移除：" + u.name()
	}
	a.saveUploadQueue()
	a.redraw()
}

// uploadQueueDialog is the upload list's own window.
func (a *app) uploadQueueDialog() {
	var add func()
	if a.profile != nil && accountExtensions().Cloud != nil {
		add = a.pickUploads
	}
	a.queueDialog(&a.up.view, a.uploadQueueEntries(), len(a.up.queue.waiting), len(a.up.queue.failed), queueSpec{
		id: "upload-queue", keys: "uq", title: "上传列表", verb: "上传", noun: "列表",
		icon: iconUpload, cancelChosen: "取消所选", preparing: true,
		add:      add,
		retry:    func(key string) { a.retryUploads(key) },
		retryAll: func() { a.retryUploads() },
		remove:   a.removeUpload,
		cancel:   a.cancelSelectedUploads,
		clear:    a.clearUploadQueue,
	})
}

// queueDialog is a queue's window.
func (a *app) queueDialog(q *queueWindow, entries []queueEntry, waiting, failed int, spec queueSpec) {
	panicStub()
}

func (a *app) queueRow(q *queueWindow, spec *queueSpec, e queueEntry, i int) {
	panicStub()
}
