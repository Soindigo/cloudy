package app

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The home page's sections under the calendar are the listener's to
// order, and to hide (#228): 今日为你推荐, 私人雷达, 官方榜单 and 推荐歌单.
// They are changed in the settings (首页与侧栏 → 首页 → 首页模块), as the
// sidebar's contents are. One shows at least.

// A homeSection is a section of the home page.
type homeSection struct {
	id, label string
	icon      *ui.SVG
}

// homeSections are the sections, in the order the page has them unless the
// listener chose another.
var homeSections = []homeSection{
	{id: "daily", label: "今日为你推荐", icon: iconSparkles},
	{id: "radar", label: "私人雷达", icon: iconRadar},
	{id: "charts", label: "官方榜单", icon: iconCharts},
	{id: "playlists", label: "推荐歌单", icon: iconNote},
}

// homeSectionOf returns the section of id.
func homeSectionOf(id string) (homeSection, bool) {
	for _, s := range homeSections {
		if s.id == id {
			return s, true
		}
	}
	return homeSection{}, false
}

// homeOrder returns the ids of all the sections in the order the listener
// chose, those unknown dropped and those it never knew of (added since)
// where they come by default, after the one before them.
func (s settings) homeOrder() []string {
	var out []string
	for _, id := range s.HomeOrder {
		if _, ok := homeSectionOf(id); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	for i, sec := range homeSections {
		if slices.Contains(out, sec.id) {
			continue
		}
		at := 0
		if i > 0 {
			at = slices.Index(out, homeSections[i-1].id) + 1
		}
		out = slices.Insert(out, at, sec.id)
	}
	return out
}

// homeOn reports whether the home page shows id: all show when the
// settings would hide every one.
func (s settings) homeOn(id string) bool {
	if !slices.Contains(s.HomeHidden, id) {
		return true
	}
	for _, sec := range homeSections {
		if !slices.Contains(s.HomeHidden, sec.id) {
			return false
		}
	}
	return true
}

// homeShown is how many sections the page shows.
func (s settings) homeShown() int {
	n := 0
	for _, sec := range homeSections {
		if s.homeOn(sec.id) {
			n++
		}
	}
	return n
}

// homeDefault reports whether the sections are as they were at first.
func (s settings) homeDefault() bool {
	for i, id := range s.homeOrder() {
		if id != homeSections[i].id || !s.homeOn(id) {
			return false
		}
	}
	return true
}

// setHomeShown shows id on the home page, or hides it: never the last one.
func (a *app) setHomeShown(id string, on bool) {
	s := &a.settings
	if !on && s.homeOn(id) && s.homeShown() <= 1 {
		return
	}
	s.HomeHidden = slices.DeleteFunc(slices.Clone(s.HomeHidden), func(x string) bool { return x == id })
	if !on {
		s.HomeHidden = append(s.HomeHidden, id)
	}
	a.changed()
}

// homeReorder keeps shown, the ids of the sections shown, as their order,
// those hidden where they were.
func (a *app) homeReorder(shown []string) {
	order := a.settings.homeOrder()
	k := 0
	for i, id := range order {
		if a.settings.homeOn(id) && k < len(shown) {
			order[i] = shown[k]
			k++
		}
	}
	a.settings.HomeOrder = order
	a.changed()
}

// resetHome puts the sections back as they were at first.
func (a *app) resetHome() {
	a.settings.HomeOrder, a.settings.HomeHidden = nil, nil
	a.changed()
}

// homeSummary names what the home page shows: its sections in order, and
// how many are hidden.
func (a *app) homeSummary() string {
	var shown []string
	hidden := 0
	for _, id := range a.settings.homeOrder() {
		sec, _ := homeSectionOf(id)
		if a.settings.homeOn(id) {
			shown = append(shown, sec.label)
		} else {
			hidden++
		}
	}
	text := strings.Join(shown, "、")
	if hidden > 0 {
		text += "（隐藏了 " + strconv.Itoa(hidden) + " 个）"
	}
	return text
}

// homeSettings is the sections' row in the settings, whose button opens
// the list of them under it, as the sidebar's does.
func (a *app) homeSettings(k *settingsKit) {
	panicStub()
}

// homeManager is the home page's sections: those shown, in their order,
// each dragged by its row to a new place, the others making room, each
// with a button that hides it but the last; those hidden after, each with
// a button that shows it again; and, changed, a button that puts them
// back as they were. As the sidebar's (sideManager).
func (a *app) homeManager(ink paneInk) {
	panicStub()
}
