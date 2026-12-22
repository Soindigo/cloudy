package app

import (
	"cmp"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/plugin"
)

// The login window signs in to every source that has an account, after
// Folia's (#655): the sources down the left, each with who is signed in,
// and on the right the one picked, its code to scan or its account. A
// source turned off, or kept only for matching, isn't there.

// loginSource is a source in the login window.
type loginSource struct {
	id, name string
	p        *plugin.Plugin // nil for NetEase as the main source, with a face of its own
	main     bool           // the main source, whose account is Cloudy's
	many     bool           // there are others, so that being the main one tells
	prof     *music.Account
	status   string
}

// loginSources are those the listener may sign in to: the main source
// first, then the plugins as their list has them.
func (a *app) loginSources() []loginSource {
	var list []loginSource
	if main := accountSource(); installedSource(main) {
		s := loginSource{id: main, name: accountSourceName(), prof: a.profile, status: "未登录", main: true}
		if a.signsInAsPlugin(main) {
			s.p = a.plugins.installed[main]
		}
		switch {
		case a.plugins.mainSwitching:
			s.status = "正在读取…"
		case a.profile != nil:
			s.status = cmp.Or(a.profile.Name, "已登录")
		}
		list = append(list, s)
	}
	for _, item := range a.pluginList() {
		p := a.plugins.installed[item.Info.ID]
		if p == nil || !hasPluginAccount(p) {
			continue
		}
		acc := a.pluginAccountOf(p)
		if !acc.asked {
			a.askPluginAccount(p, nil)
		}
		s := loginSource{id: item.Info.ID, name: cmp.Or(item.Info.Name, item.Info.ID), p: p, prof: acc.prof}
		switch {
		case acc.prof != nil:
			s.status = cmp.Or(acc.prof.Name, "已登录")
		case acc.failed:
			s.status = "读取失败"
		case !acc.known:
			s.status = "正在读取…"
		default:
			s.status = "未登录"
		}
		list = append(list, s)
	}
	for i := range list {
		list[i].many = len(list) > 1
	}
	return list
}

// openLoginFor opens the login window on the source of id. Nobody signed in
// to it, its sign-in starts at once.
func (a *app) openLoginFor(id string) {
	if id == accountSource() && !a.signsInAsPlugin(id) {
		if a.profile == nil {
			a.openLogin()
			return
		}
		a.closePrivateMessages()
		a.login = loginState{open: true, gen: a.login.gen + 1, pick: id}
		return
	}
	p := a.plugins.installed[id]
	if !a.signsInAsPlugin(id) {
		return
	}
	a.closePrivateMessages()
	a.login = loginState{open: true, gen: a.login.gen + 1, pick: id}
	a.askPluginAccount(p, func(s *pluginAccount) {
		l := &a.pluginUI.login
		if a.login.open && a.login.pick == id && s.prof == nil && !s.failed && !(l.open && l.p == p) {
			a.openPluginLogin(p)
		}
	})
}

// loginDialog is the login window.
func (a *app) loginDialog() {
	panicStub()
}

// loginColumn lists the sources, and the way to add one.
func (a *app) loginColumn(ink paneInk, list []loginSource) {
	panicStub()
}

// loginSourceRow is the row of s, at in the list. The row picked lies on
// the lens (loginLens), which slides to it.
func (a *app) loginSourceRow(ink paneInk, s loginSource, at int, next map[string]int) {
	panicStub()
}

// sourceMark is a source's first letter on a round tile of its color, for
// one with no picture of its own.
func (a *app) sourceMark(id, name string, size float32) {
	// TODO(mygo 1.0): .LinearGradient(colorSurface(a.sourceColor(id))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, ui.GradientFill(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), ui.GradientFill(colorSurface(a.sourceColor(id)))).Children(func() {
		ui.Text(firstLetter(name)).Style(style.FontSize(size*0.44), style.FontWeight(600), style.TextColor(white))
	})
}

// mainTag marks the main source's row, in its color.
func (a *app) mainTag(id string) {
	color := a.sourceColor(id)
	ink := color.Mix(white, 0.35)
	if !a.pal.dark {
		ink = color.Mix(style.RGB(0, 0, 0), 0.2)
	}
	// TODO(mygo 1.0): .Background(color.Alpha(0.18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Height(17), style.Padding(0, 6, 0, 6), style.Radius(999), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Background(color.Alpha(0.18))).Children(func() {
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("主平台").Style(style.FontSize(10.5), style.FontWeight(600), style.TextColor(ink))
	})
}

// accountFace is the account signed in on the side: its picture in a ring of
// its source's color, the source's mark at its corner.
func (a *app) accountFace(ink paneInk, s loginSource, size float32) {
	color := a.sourceColor(s.id)
	ring := size + 8
	ui.Box().Style(style.Width(ring), style.Height(ring), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		// TODO(mygo 1.0): .Border(color.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Width(ring), style.Height(ring), style.Radius(ring/2), style.BorderWidth(1.5), style.BorderColor(color.Alpha(0.55)))
		pic := ui.Box().Key("login-face").Style(style.Width(size), style.Height(size), style.NoShrink(true))
		if b := pic.Bounds(); b.W > 0 {
			a.lm.face = b
		}
		pic.Children(func() { a.accountPicture(s.prof.ImageURL, firstLetter(cmp.Or(s.prof.Name, s.name)), color, size) })
		if s.p != nil || s.id != music.NetEase || s.many {
			mark := float32(24)
			// TODO(mygo 1.0): .LinearGradient(colorSurface(color)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, ui.GradientFill(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Position(style.Absolute), style.Right(0), style.Bottom(0), style.Width(mark), style.Height(mark), style.Radius(mark/2), style.Align(style.Center), style.Justify(style.Center), ui.GradientFill(colorSurface(color)), style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: style.RGBA(0, 0, 0, 0.3)})).Children(func() {
				ui.Text(firstLetter(s.name)).Style(style.FontSize(11), style.FontWeight(700), style.TextColor(white))
			})
		}
	})
}

// loginSide is the picked source: its sign-in, or who is signed in.
func (a *app) loginSide(ink paneInk, side ui.Element, list []loginSource) {
	var picked *loginSource
	for i := range list {
		if list[i].id == a.login.pick {
			picked = &list[i]
		}
	}
	a.loginSee(side, a.loginSceneOf(picked))
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case picked == nil && len(list) > 0:
		// What was picked went, turned off: the first in its place.
		a.openLoginFor(list[0].id)
	case picked == nil:
		ui.Text("还没有能登录的音源").Style(style.FontSize(20), style.FontWeight(700))
		// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("装一个支持登录的音源插件，就能在这里登录").Style(style.FontSize(13), style.TextColor(ink.muted), style.TextAlign(style.Center))
	case picked.main && a.plugins.mainSwitching:
		ui.Text(loginTitle(picked.name)).Style(style.FontSize(20), style.FontWeight(700), style.TextAlign(style.Center))
		// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("正在读取账号…").Style(style.FontSize(13), style.TextColor(ink.muted))
	case picked.p == nil && (picked.prof == nil || a.login.finished):
		a.neteaseLogin(side)
	case picked.p != nil && a.pluginUI.login.open && a.pluginUI.login.p == picked.p:
		a.pluginLoginSide()
	case picked.prof != nil:
		a.loginAccount(ink, *picked)
	default:
		a.loginOut(ink, *picked)
	}
}

// loginAccount is who is signed in to s, and the way out, asked about
// first.
func (a *app) loginAccount(ink paneInk, s loginSource) {
	panicStub()
}

// loginOut is a source nobody is signed in to, with no sign-in under way:
// as one failed or was closed, or its account couldn't be read.
func (a *app) loginOut(ink paneInk, s loginSource) {
	ui.Text(loginTitle(s.name)).Style(style.FontSize(20), style.FontWeight(700), style.TextAlign(style.Center))
	sub := "还没有登录"
	switch s.status {
	case "读取失败":
		sub = "没能读取账号，可以重新登录"
	case "正在读取…":
		sub = "正在读取账号…"
	}
	// TODO(mygo 1.0): .TextColor(ink.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(sub).Style(style.FontSize(13), style.TextColor(ink.muted), style.TextAlign(style.Center))
	if s.status == "正在读取…" {
		return
	}
	ui.Box().Style(style.Margin(14, 0, 0, 0)).Children(func() {
		// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
		pillButton(nil, "登录", a.pal.accent, a.pal.onAccent).OnClick(func() {
			a.openPluginLogin(s.p)
		})
	})
}
