package app

import (
	"fmt"

	"github.com/nya-owo/cloudy/internal/download"
	"github.com/nya-owo/cloudy/internal/music"
)

type downloadDelete struct {
	open  bool
	track music.Track
	path  string
	items []download.Item
}

// confirmDeleteDownload asks before a file the listener downloaded leaves
// the disk. A file playing is left until another song is chosen.
func (a *app) confirmDeleteDownload(tr music.Track) {
	path := tr.LocalPath
	if path == "" {
		a.loadDownloads(false)
		for _, it := range a.dl.items {
			if it.Track.Ref() == tr.Ref() {
				path = it.Path
				break
			}
		}
	}
	if path == "" {
		a.toast = "没有找到这首歌的本地文件"
		a.redraw()
		return
	}
	if cur := a.pl.Current(); cur != nil && cur.LocalPath != "" && downloadPathKey(cur.LocalPath) == downloadPathKey(path) {
		a.toast = "这首歌正在播放，请先切歌再删除"
		a.redraw()
		return
	}
	a.dl.deletion = downloadDelete{open: true, track: tr, path: path}
	a.redraw()
}

func (a *app) confirmDeleteSelectedDownloads() {
	items := a.downloadBatchItems()
	if len(items) == 0 {
		return
	}
	a.dl.deletion = downloadDelete{open: true, items: items}
	a.redraw()
}

func (a *app) deleteDownload() {
	d := &a.dl.deletion
	if len(d.items) > 0 {
		a.deleteDownloadItems(d.items)
		return
	}
	if d.path == "" {
		d.open = false
		return
	}
	if err := removeDownload(d.path); err != nil {
		a.toast = "无法删除本地文件，请先切歌后再试"
		a.redraw()
		return
	}
	a.dropEmptyDownloadDirs(d.path)
	keep := a.dl.items[:0]
	for _, it := range a.dl.items {
		if it.Track.Ref() != d.track.Ref() && downloadPathKey(it.Path) != downloadPathKey(d.path) {
			keep = append(keep, it)
		}
	}
	a.dl.items = keep
	a.noteDownloads()
	if err := a.saveDownloads(); err != nil {
		a.toast = "已删除文件，但下载记录没有保存"
	} else {
		a.toast = "已从本地删除：" + d.track.Name
	}
	d.open = false
	a.redraw()
}

// deleteDownloadItems deletes the chosen files, keeping one that is playing
// and any one the file system refuses. Its index entries go with the files.
func (a *app) deleteDownloadItems(items []download.Item) {
	d := &a.dl.deletion
	removed := map[string]bool{}
	failed := 0
	playing := a.pl.Current()
	for _, it := range items {
		if playing != nil && playing.LocalPath != "" && downloadPathKey(playing.LocalPath) == downloadPathKey(it.Path) {
			failed++
			continue
		}
		if err := removeDownload(it.Path); err != nil {
			failed++
			continue
		}
		a.dropEmptyDownloadDirs(it.Path)
		removed[downloadPathKey(it.Path)] = true
	}
	keep := a.dl.items[:0]
	for _, it := range a.dl.items {
		if !removed[downloadPathKey(it.Path)] {
			keep = append(keep, it)
		}
	}
	a.dl.items = keep
	a.noteDownloads()
	n := len(removed)
	if err := a.saveDownloads(); err != nil {
		a.toast = fmt.Sprintf("已删除 %d 首，但下载记录没有保存", n)
	} else if failed > 0 {
		a.toast = fmt.Sprintf("已删除 %d 首，%d 首未删除", n, failed)
	} else {
		a.toast = fmt.Sprintf("已从本地删除 %d 首", n)
	}
	a.batch = batchSelection{}
	d.open = false
	a.redraw()
}

func (a *app) downloadDeleteDialog() {
	panicStub()
}
