package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// localPage lists the listener's own music, in the folders they chose, as
// a playlist is listed: searched, sorted, and by album or artist under
// titles of their own.
func (a *app) localPage() {
	panicStub()
}

// libraryScanText says how far the reading of the folders has come.
func (a *app) libraryScanText() string {
	panicStub()
	var r0 string
	return r0
}

// localEmpty says why the page lists nothing, and what to do.
func (a *app) localEmpty(title, body string) {
	p := a.pal
	top, bottom := a.insets()
	// TODO(mygo 1.0): .Padding(top) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Grow(1), s.Padding(top, 0, bottom, 0), s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconFolder).Style(s.Width(56), s.Height(56), s.TextColor(p.faint))
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(600))
		// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(body).Style(s.FontSize(12.5), s.TextColor(p.muted), s.MaxWidth(560), s.TextAlign(s.Center))
		ui.Row().Style(s.Wrap(true), s.GapX(10), s.GapY(8)).Children(func() {
			// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
			pillButton(iconPlus, "添加文件夹", p.accent, p.onAccent).OnClick(func() {
				a.pickLibraryFolder()
			})
			if len(a.settings.LocalFolders) > 0 {
				a.localFoldersButton(true)
				// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
				pillButton(iconReload, "重新扫描", p.hover.Over(p.bg), p.text).OnClick(func() {
					a.scanLibraryLater()
				})
			}
		})
	})
}

// localHeader is the page as a playlist is (listHeader): a cover of its
// songs, what it says, and what plays it or changes its folders.
func (a *app) localHeader() {
	tracks := a.lib.tracks
	var total time.Duration
	var size int64
	for i := range tracks {
		total += tracks[i].Length()
	}
	for _, it := range a.lib.items {
		size += it.Size
	}
	meta := fmt.Sprintf("%d 首 · %s · %s · %d 个文件夹", len(tracks), longTime(total), sizeText(size), len(a.settings.LocalFolders))
	if scanning, _, _ := a.scanningLibrary(); scanning {
		meta += " · " + a.libraryScanText()
	}
	covers := listCovers(tracks)
	cover := ""
	if len(covers) > 0 {
		cover = covers[0]
	}
	a.listHeader(listHead{
		kind: "本地", title: "本地音乐", meta: meta, warn: a.lib.err,
		cover: cover, covers: covers, tracks: tracks,
		buttons: func(words bool) { a.localFoldersButton(words) },
		more: func() [][]menuAction {
			return [][]menuAction{{
				{label: "添加文件夹…", icon: iconPlus, do: a.pickLibraryFolder},
				{label: "重新扫描", icon: iconReload, do: func() {
					a.scanLibraryLater()
					a.toast = "正在重新读取本地音乐"
				}},
			}}
		},
	})
}

// localFoldersButton lists the library's folders, each to open or take out.
// words leaves it its words, as the buttons beside it.
func (a *app) localFoldersButton(words bool) {
	panicStub()
}
