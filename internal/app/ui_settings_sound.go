package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// 播放's picture is the way a song's sound goes, from its file to the
// ear: a node for each thing done to it on the way, the one chosen set in
// the bar under them.

// soundNode is one of them.
type soundNode int

const (
	soundQuality soundNode = iota
	soundNormalize
	soundEffects
	soundTransition
	soundOutput
)

// The nodes' pictures, of 132 by 72, each going on from the one before.
var soundArts = [...]string{
	soundQuality:    "M0 36 H10 V24 H20 V13 H31 V25 H42 V38 H52 V50 H63 C74 60 80 58 88 40 S104 12 114 24 S124 36 132 36",
	soundNormalize:  "M0 36 H8 M124 36 H132",
	soundEffects:    "M0 36 C16 36 20 50 34 50 S52 16 68 16 S92 30 100 40 S118 36 132 36",
	soundTransition: "M0 36 C10 36 10 16 24 16 H46 C70 16 68 56 92 56 M132 36 C122 36 122 16 108 16 H86 C62 16 64 56 40 56",
	soundOutput:     "M0 36 H40 M40 26 H50 L64 14 V58 L50 46 H40 V26 M76 26 C84 31 84 41 76 46 M86 18 C99 27 99 45 86 54 M96 10 C114 23 114 49 96 62",
}

// Those of the ways one song goes on to the next, of 170 by 56.
var transitionArts = [...]string{
	transitionOff:   "M4 44 V16 H80 V44 M90 44 V16 H166 V44",
	transitionFade:  "M4 14 H56 C84 14 92 46 112 46 M166 14 H114 C86 14 78 46 58 46",
	transitionSmart: "M4 14 H70 L104 46 M166 14 H104 L70 46",
}

// pathIn is the path d, in a box of w by h, stretched to r. d has the
// absolute commands of an SVG's M, L, H, V, C and S.
func pathIn(d string, r ui.Rect, w, h float32) *ui.Path {
	path := &ui.Path{}
	var op byte
	var in []float32
	var at, ctl ui.Point
	pt := func(i int) ui.Point { return ui.Point{X: r.X + in[i]*r.W/w, Y: r.Y + in[i+1]*r.H/h} }
	for _, f := range strings.Fields(d) {
		if f[0] >= 'A' && f[0] <= 'Z' {
			op, f, in = f[0], f[1:], in[:0]
		}
		v, _ := strconv.ParseFloat(f, 32)
		in = append(in, float32(v))
		need := map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4}[op]
		if len(in) < need {
			continue
		}
		switch op {
		case 'M':
			at = pt(0)
			path.MoveTo(at.X, at.Y)
		case 'L':
			at = pt(0)
			path.LineTo(at.X, at.Y)
		case 'H':
			at.X = r.X + in[0]*r.W/w
			path.LineTo(at.X, at.Y)
		case 'V':
			at.Y = r.Y + in[0]*r.H/h
			path.LineTo(at.X, at.Y)
		case 'C', 'S':
			first := ui.Point{X: 2*at.X - ctl.X, Y: 2*at.Y - ctl.Y}
			if op == 'C' {
				first = pt(0)
			}
			ctl, at = pt(need-4), pt(need-2)
			path.CubeTo(first.X, first.Y, ctl.X, ctl.Y, at.X, at.Y)
		}
		in = in[:0]
	}
	return path
}

// drawSoundNode draws node n in r.
func drawSoundNode(p *ui.Painter, r ui.Rect, n soundNode, color style.Color) {
	p.StrokePath(pathIn(soundArts[n], r, 132, 72), 2.25, color)
	x := func(v float32) float32 { return r.X + v*r.W/132 }
	switch n {
	case soundNormalize:
		// Loud and quiet, then all as loud.
		for i, h := range []float32{14, 42, 22, 54, 10, 28, 28, 28, 28, 28} {
			at := 18 + float32(i)*10
			if i >= 5 {
				at += 6
			}
			p.Fill(ui.Rect{X: x(at) - 3, Y: r.Y + (r.H-h)/2, W: 6, H: h}, color, 3)
		}
	case soundEffects:
		for _, at := range []ui.Point{{X: 34, Y: 50}, {X: 68, Y: 16}, {X: 100, Y: 40}} {
			p.Fill(ui.Rect{X: x(at.X) - 5, Y: r.Y + at.Y - 5, W: 10, H: 10}, color, 5)
		}
	}
}

// soundChain is the nodes, and what the one chosen has to set.
func (a *app) soundChain(k *settingsKit) {
	panicStub()
}

// A qualityChoice is a source whose songs' quality is chosen here: its
// levels, what each needs, and the one chosen.
type qualityChoice struct {
	name   string
	labels []string       // as 无损（FLAC）
	needs  []*music.Needs // the membership each takes, or nil
	chosen int
	pick   func(i int)
}

func (q qualityChoice) now() string {
	if q.chosen < 0 || q.chosen >= len(q.labels) {
		return "默认"
	}
	return qualityShort(q.labels[q.chosen])
}

// qualitySources are those there are, the account's first.
func (a *app) qualitySources() []qualityChoice {
	var out []qualityChoice
	add := func(info music.Info) {
		levels := levelsOf(info.ID)
		if len(levels) == 0 {
			return
		}
		q := qualityChoice{name: info.Name, chosen: -1, pick: func(i int) {
			if why := a.levelLocked(info.ID, levels[i]); why != "" {
				a.toast = why
				return
			}
			a.setQuality(info.ID, levels[i].ID)
		}}
		if info.ID == music.NetEase {
			q.chosen = 2 // what an unknown level plays as
		}
		now := a.qualityFor(info.ID)
		for i, l := range levels {
			q.labels, q.needs = append(q.labels, l.Label), append(q.needs, l.Needs)
			if l.ID == now {
				q.chosen = i
			}
		}
		out = append(out, q)
	}
	if src, err := sources.Of(music.Ref{Source: accountSource()}); err == nil {
		add(src.Info())
	}
	for _, src := range sources.All() {
		if info := src.Info(); info.ID != accountSource() {
			add(info)
		}
	}
	return out
}

// qualityLadder is a source's levels as steps, each to choose.
func (a *app) qualityLadder(k *settingsKit, srcs []qualityChoice) {
	panicStub()
}

// normalizePane is 音量均衡: four songs as loud as they are, or all as loud.
func (a *app) normalizePane(k *settingsKit) {
	panicStub()
}

func (a *app) normalizeSwitch(k *settingsKit) {
	k.toggle("normalize", "音量均衡", &a.settings.Normalize, false, func() { a.pl.SetVolume(a.volume) })
}

// effectsPane is 音效: the curve of what is on.
func (a *app) effectsPane(k *settingsKit) {
	panicStub()
}

// effectsRow is whether the effects are on, their preset, and the way to
// all of them.
func (a *app) effectsRow(k *settingsKit) {
	panicStub()
}

// The ways one song goes on to the next, as they are called, and what each
// does.
var (
	transitionLabels = []string{"关闭", "淡入淡出", "智能混音"}
	transitionTips   = []string{
		"一首放完再放下一首",
		"每首歌快结束时渐渐变轻，下一首渐渐响起",
		"像 DJ 一样接歌：先听两首歌的节奏和结尾，再自动决定是在鼓点上直接切过去，还是慢慢叠过去；两首速度接近时会对齐鼓点。不会盖住最后一句歌词，专辑里连着的歌照原样播放",
	}
)

func (a *app) chooseTransition(i int) {
	a.settings.setTransition(i)
	a.changed()
	a.useAutomix()
}

// transitionPane is 歌曲过渡: each way of it a card.
func (a *app) transitionPane(k *settingsKit) {
	panicStub()
}

// transitionRows are what the way chosen has to set.
func (a *app) transitionRows(k *settingsKit) {
	s := &a.settings
	a.automixRow(k, s.transition() == transitionSmart)
	k.sub("使用完全体", "打开后，换歌前后约两分钟，后台会额外占用 400 MB～1 GB 内存", s.transition() == transitionSmart && a.automixReady(), func() {
		k.toggle("automix-use", "使用完全体", &s.AutomixUse, false, a.useAutomix)
	})
	k.sub("鼓点加花", "换歌前，上一首的鼓越敲越密、越来越快，在下一首进来的那一刻落下", a.automixInUse(), func() {
		k.toggle("build-up", "鼓点加花", &s.BuildUp, false, nil)
	})
	k.sub("淡入淡出时长", "两首歌最多重叠的时间；歌很短时会缩短，不超过一首的四分之一", s.transition() == transitionFade, func() {
		labels := make([]string, len(crossfadeChoices))
		chosen := ""
		for i, n := range crossfadeChoices {
			labels[i] = fmt.Sprintf("%d 秒", n)
			if n == a.crossfadeSec() {
				chosen = labels[i]
			}
		}
		k.choose("crossfade-sec", "淡入淡出时长", chosen, labels, func(i int) {
			s.CrossfadeSec = crossfadeChoices[i]
			a.changed()
		})
	})
}

// outputPane is 输出设备: a card for each device, and 独占模式.
func (a *app) outputPane(k *settingsKit) {
	panicStub()
}

// soundRows are the chain's settings as rows, for the search.
func (a *app) soundRows(k *settingsKit) {
	s := &a.settings
	k.group("音质与声音", func() {
		for i, q := range a.qualitySources() {
			label := "播放音质"
			if i > 0 || !installedSource(accountSource()) {
				label = q.name + "音质"
			}
			chosen := ""
			if q.chosen >= 0 {
				chosen = q.labels[q.chosen]
			}
			k.row(label, "切换后立即生效；会员不够时，播放所能播放的最高音质", func() {
				k.chooseLevel(fmt.Sprint("quality-", i), label, chosen, q.labels, q.needs, q.pick)
			})
		}
		k.row("音量均衡", "按音源提供的响度调整音量，让每首歌听起来一样响", func() { a.normalizeSwitch(k) })
		k.row("歌曲过渡", "一首歌放完、接上下一首的方式，只对歌曲生效；开启后手动切歌也会短暂淡入淡出", func() {
			i := s.transition()
			if k.pickTips("transition", &i, transitionTips, transitionLabels...) {
				a.chooseTransition(i)
			}
		})
		a.transitionRows(k)
		a.effectsRow(k)
		// TODO(mygo 1.0): outputRow reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
		a.outputRow(k.row)
		a.exclusiveRow(k)
	})
}

// settingsPlaybackPage is 播放.
func (a *app) settingsPlaybackPage(k *settingsKit) {
	panicStub()
}
