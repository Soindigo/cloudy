package app

import (
	"math"
	"runtime"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 歌词's picture is a screen with the three places lyrics show: Now
// Playing's window, the line on the desktop and the one in the taskbar.
// The one chosen, there or in the tabs under it, is set under them; the
// picture is as they are set.

// lyricPlace is one of them.
type lyricPlace int

const (
	lyricsNowPlaying lyricPlace = iota
	lyricsDesk
	lyricsTaskbar
)

const lyricArtH = 344

var lyricDusk = themed(660, lyricArtH, func(bool) string {
	return `<path d="M0 214C90 170 170 204 250 186S430 150 520 190S620 206 660 192V344H0Z" fill="#6f5580"/><path d="M0 262C110 214 210 262 330 236S540 214 660 250V344H0Z" fill="#4a3f6b"/><path d="M0 306C120 276 260 316 400 288S590 284 660 300V344H0Z" fill="#2c2a4e"/>`
})

// sampleLyrics are the lines the pictures show, the third the one sung, as
// far as sampleSung and then sampleRest.
var sampleLyrics = []string{"城市慢慢安静", "你从街角走来", sampleSung + sampleRest, "让路灯先唱一句", "再说晚安"}

const sampleSung, sampleRest = "把晚风", "调小一点"

// previewLines are lyrics as Now Playing has them set, the line sung of
// size at their usual scale.
func (a *app) previewLines(size float32) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// edged is a line of a desktop style: its words in color, on their edge.
func edged(s string, size float32, weight int, color, edge style.Color) {
	ui.Box().Key(s).Style(style.NoShrink(true)).Children(func() {
		text := func(key any, col style.Color) ui.Element {
			return ui.Text(s).Key(key).Style(style.FontSize(size), style.FontWeight(style.Weight(weight)), style.LineHeight(1.3), style.TextColor(col), style.SingleLine(true))
		}
		if edge.A == 0 {
			text("ink", color)
			return
		}
		// What is positioned paints over what is not: this holds the place
		// of the words, positioned over their edge.
		text("room", style.Transparent).Style(style.Opacity(0))
		width := max(1, size*0.055)
		for i := range 8 {
			turn := float64(i) * math.Pi / 4
			// TODO(mygo 1.0): .Left(width * float32(math.Cos(turn))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(width * float32(math.Sin(turn))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			text(i, edge).Style(style.Position(style.Absolute), style.Left(width*float32(math.Cos(turn))), style.Top(width*float32(math.Sin(turn))))
		}
		text("ink", color).Style(style.Position(style.Absolute), style.Left(0), style.Top(0))
	})
}

// deskSample is the line on the desktop in style look, as it is set.
func (a *app) deskSample(look deskLook) {
	s := &a.settings
	size := float32(21)
	if s.DeskScale > 0 {
		size *= float32(s.DeskScale)
	}
	rest := look.unsung
	if !s.DeskWords {
		rest = look.sung
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if s.DeskVertical {
		size *= 0.86
		ui.Column().Style(style.Padding(14, 11), style.Align(style.Center)).Children(func() {
			for i, r := range sampleSung + sampleRest {
				edged(string(r), size, 700, pick2(i < len(sampleSung), look.sung, rest), look.edge)
			}
		})
		return
	}
	ui.Column().Style(style.Padding(9, 22), style.Gap(2), style.Align(style.Center)).Children(func() {
		ui.Row().Children(func() {
			edged(sampleSung, size, 700, look.sung, look.edge)
			edged(sampleRest, size, 700, rest, look.edge)
		})
		edged("Turn the evening wind down", 12, 500, look.second, look.edge)
	})
}

// lyricPicture is the screen, and the tabs of its places.
func (a *app) lyricPicture(k *settingsKit) {
	panicStub()
}

// deskLyricSwitch and taskbarLyricSwitch have the lyrics show there; turned on, what
// they have to set comes with them.
func (a *app) deskLyricSwitch(k *settingsKit) {
	k.toggle("desk-lyrics", "桌面歌词", &a.settings.DeskLyrics, false, func() {
		if a.settings.DeskLyrics {
			a.settingsView.lyricPlace = lyricsDesk
		}
		a.applyDeskLyrics()
	})
}

func (a *app) taskbarLyricSwitch(k *settingsKit) {
	k.toggle("taskbar-lyrics", "任务栏歌词", &a.settings.TaskbarLyrics, false, func() {
		if a.settings.TaskbarLyrics {
			a.settingsView.lyricPlace = lyricsTaskbar
		}
		a.applyTaskbarLyrics()
	})
}

// An onOff is a setting with nothing but a switch, among others of its
// kind: name is what the switch is called where its label is too short.
type onOff struct {
	key, label, name, desc string
	on                     *bool
	then                   func()
}

// switches are settings of on or off, two to a line; while searching, a
// row each.
func (k *settingsKit) switches(key string, all ...onOff) {
	panicStub()
}

// nowPlayingLyricRows set Now Playing's lyrics.
func (a *app) nowPlayingLyricRows(k *settingsKit) {
	panicStub()
}

// deskLyricRows set the desktop's.
func (a *app) deskLyricRows(k *settingsKit) {
	s := &a.settings
	k.block("样式 桌面歌词样式 深色胶囊 浅色胶囊 白字描边 彩色描边 无背景", func() { a.deskStyleRow(k) })
	k.row("字号", "", func() {
		labels, values := scaleChoices(int(deskScaleMin*100), int(deskScaleMax*100))
		k.choose("desk-scale", "桌面歌词字号", scaleLabel(s.DeskScale), labels, func(i int) {
			s.DeskScale = values[i]
			a.changed()
		})
	})
	whole, vertical := !s.DeskWords, s.DeskVertical
	all := []onOff{
		{"desk-lock", "锁定", "锁定桌面歌词", "鼠标穿过歌词，不挡住下面的内容", &s.DeskLock, a.applyDeskLyrics},
		{"desk-vertical", "竖排", "竖排桌面歌词", "歌词竖着排列，一字一行，翻译在左侧", &vertical, func() { a.setDeskVertical(vertical) }},
		{"desk-words", "整行亮起", "桌面歌词整行亮起", "打开后当前这一句整句一起亮起；关闭时唱到哪里亮到哪里（逐字）", &whole, func() { s.DeskWords = !whole }},
		{"desk-hide-stopped", "停止播放时隐藏", "停止播放时隐藏桌面歌词", "暂停或停止后自动隐藏，继续播放时再出现", &s.DeskHideStopped, nil},
	}
	if runtime.GOOS == "windows" {
		all = append(all, onOff{"desk-over-fullscreen", "全屏时也显示", "全屏时也显示桌面歌词", "关闭时，玩全屏游戏或看全屏视频会自动隐藏桌面歌词，避免掉帧", &s.DeskOverFullscreen, nil})
	}
	k.switches("desk", all...)
}

// deskStyleRow is the desktop's styles, each a word set in it.
func (a *app) deskStyleRow(k *settingsKit) {
	panicStub()
}

// taskbarLyricRows set the taskbar's.
func (a *app) taskbarLyricRows(k *settingsKit) {
	s := &a.settings
	k.row("位置", "自动：任务栏居中时放在开始按钮左边，靠左时放在托盘旁边", func() {
		sides := []string{"", "left", "right"}
		i := 0
		for j, side := range sides {
			if side == s.TaskbarLyricsSide {
				i = j
			}
		}
		if k.pick("taskbar-lyrics-side", "任务栏歌词位置", &i, "自动", "左侧", "右侧") {
			s.TaskbarLyricsSide = sides[i]
			a.tb.placed = tbRect{}
			a.placeTaskbarLyrics()
			a.changed()
		}
	})
}

// settingsLyricsPage is 歌词.
func (a *app) settingsLyricsPage(k *settingsKit) {
	panicStub()
}
