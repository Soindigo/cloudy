package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// updateNotes are the release notes of an update the app installed, kept
// for the first launch of it.
type updateNotes struct {
	Version string `json:"version"`
	Notes   string `json:"notes"`
	// Back is set when it is older than the version that installed it.
	Back bool `json:"back,omitempty"`
}

// whatsNewState is the announcement board: at the first launch after an
// update, and only then, what the version brought on its left, and on its
// right what is for now, each said once: the official NetEase plugin to
// install, the call for sources, the QQ group, and what the update left to
// try. With nothing for the right it is one column of notes, as it is when
// opened again from the settings.
type whatsNewState struct {
	open    bool
	back    bool // the version is the release, from a preview
	version string
	notes   string
	loading bool // the notes are on their way from GitHub
	// cover also says that the cover backgrounds are on, which came on by
	// themselves with the update that brought them.
	cover bool
	// try also says, once, what there is to try that the update left off:
	// the liquid glass of the menus and the dialogs, and the analysis pane.
	try bool
	// plugin offers the official NetEase plugin to a listener of 1.x with
	// no source; group tells of the QQ group; call asks for help with
	// sources.
	plugin, group, call bool
	copied              time.Time // when the group's number was copied
}

// cards reports whether the board has anything for its right.
func (w *whatsNewState) cards() bool { return w.plugin || w.group || w.call || w.cover || w.try }

// releaseRepo is where the releases, and their notes, are.
const releaseRepo = "nya-owo/cloudy"

// fetchReleaseNotes asks GitHub for the notes of version's release, for an
// update the app did not install itself; tests swap it.
var fetchReleaseNotes = func(ctx context.Context, version string) (string, error) {
	url := "https://api.github.com/repos/" + releaseRepo + "/releases/tags/" + releaseTag(version)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("release notes: %s", res.Status)
	}
	var release struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(res.Body).Decode(&release); err != nil {
		return "", err
	}
	return release.Body, nil
}

// sameVersion reports whether a and b name one version, with or without
// the v of a tag.
func sameVersion(a, b string) bool {
	a, b = strings.TrimPrefix(strings.TrimSpace(a), "v"), strings.TrimPrefix(strings.TrimSpace(b), "v")
	return a != "" && a == b
}

// noteVersion notes the version running. The first launch after an update
// opens the board, once: a first install has nothing to say, and a
// development build no version.
func (a *app) noteVersion(current string) {
	s := &a.settings
	if current == "" || sameVersion(s.LastVersion, current) {
		return
	}
	// Settings from before LastVersion was kept are an update too.
	updated := s.LastVersion != "" || s.loaded
	notes, back := "", false
	if n := s.UpdateNotes; n != nil && sameVersion(n.Version, current) {
		notes, back = n.Notes, n.Back
	}
	cover := updated && !s.CoverNoticed && !s.GlobalGlass && (s.sidebarGlass() || s.mainGlass())
	try := updated && !s.TryNoticed
	group := updated && !s.GroupNoticed
	call := updated && !s.SourcesCalled
	s.LastVersion, s.UpdateNotes, s.CoverNoticed, s.TryNoticed = current, nil, true, true
	if updated {
		s.GroupNoticed, s.SourcesCalled = true, true
	}
	s.save()
	a.settleChannel(current)
	if !updated {
		return
	}
	// The NetEase plugin, offered before the board was up, goes on it.
	plugin := a.pluginUI.offer
	a.pluginUI.offer = false
	a.whatsNew = whatsNewState{open: true, back: back, version: current, notes: notes,
		cover: cover, try: try, plugin: plugin, group: group, call: call}
	if notes == "" {
		a.fetchWhatsNew(current)
	}
}

// openWhatsNew opens the board again from the settings, on the notes of the
// version running alone.
func (a *app) openWhatsNew() {
	v := appVersion()
	a.whatsNew = whatsNewState{open: true, version: v}
	a.fetchWhatsNew(v)
}

// fetchWhatsNew fetches the notes of version from GitHub for the board.
func (a *app) fetchWhatsNew(version string) {
	a.whatsNew.loading = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		notes, err := fetchReleaseNotes(ctx, version)
		a.post(func() {
			w := &a.whatsNew
			if !sameVersion(w.version, version) {
				return
			}
			w.loading = false
			if err == nil {
				w.notes = notes
			}
			a.redraw()
		})
	}()
}

// whatsNewDialog is the board: the version updated to and what it brought,
// and beside them, the cards of what is for now.
func (a *app) whatsNewDialog() {
	panicStub()
}

// boardNotes is the board's left: the notes, in a box that scrolls, most
// tall at most, or as tall as the board lets it when most is 0.
func (a *app) boardNotes(ink paneInk, most float32) {
	w := &a.whatsNew
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case w.loading:
		// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("正在获取更新内容…").Style(style.FontSize(13), style.TextColor(ink.muted))
	case len(updateNotesLines(w.notes)) == 0:
		// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没能获取更新内容，可以到 GitHub 查看。").Style(style.FontSize(13), style.TextColor(ink.muted))
	case most > 0:
		a.notesBoxSized(w.version, w.notes, ink, most, 13)
	default:
		lines := updateNotesLines(w.notes)
		if sameVersion(lines[0], w.version) {
			lines = lines[1:]
		}
		// TODO(mygo 1.0): .Background(ink.hover) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(ink.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Key("board-notes").Style(style.Grow(1), style.Shrink(1), style.MinHeight(0), style.Padding(14, 18), style.Radius(20), style.Background(ink.hover), style.BorderWidth(0.5), style.BorderColor(ink.line)).Children(func() {
			ui.Column().Style(style.Gap(7)).Children(func() {
				for _, line := range lines {
					// TODO(mygo 1.0): .TextColor(ink.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(line).Style(style.FontSize(13.5), style.TextColor(ink.text), style.LineHeight(1.6))
				}
			})
		})
	}
}

// boardCard is a card of the board's right, in the accent when it asks
// for something to be done.
func (a *app) boardCard(key string, ink paneInk, asks bool, body func()) {
	fill, edge := ink.hover, ink.line
	if asks {
		fill, edge = a.pal.accent.Alpha(0.1), a.pal.accent.Alpha(0.3)
	}
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Key(key).Style(style.Gap(10), style.Padding(16, 18), style.Radius(20), style.Background(fill), style.BorderWidth(0.5), style.BorderColor(edge)).Children(body)
}

// boardCards are the board's cards, what asks for something first.
func (a *app) boardCards(ink paneInk) {
	panicStub()
}

// callForSources asks, on the board and in 关于, for help with sources.
const callForSources = "Cloudy 现在能接入任何音源插件。会写 JavaScript 的朋友，欢迎来做其他平台的音源，或帮忙完善网易云插件。"

// pluginDocsURL is how a plugin is made.
// The contract lives beside the official plugin until the split reaches main.
const pluginDocsURL = "https://github.com/nya-owo/cloudy-netease/blob/main/docs/plugins.zh-CN.md"
