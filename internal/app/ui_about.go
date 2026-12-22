package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/nya-owo/cloudy/internal/cloudmark"
)

// qqGroup is the listeners' QQ group.
const qqGroup = "573579446"

// copiedFor is how long 复制群号 says 已复制 after a copy.
const copiedFor = 1600 * time.Millisecond

// settingsAboutPage is 关于: the app and its updates, who has supported it,
// where to talk, and where its source is.
func (a *app) settingsAboutPage(k *settingsKit) {
	k.lead("", func() {
		k.block("软件信息 版本 当前版本 检查更新 更新公告 更新内容 "+appVersion(), func() { a.aboutHero(k) })
		if a.updates {
			a.updateRows(k)
		}
	})
	k.bare("", supportWords, func() { a.supportStrip(k) })
	a.talkGroup(k)
	k.bare("", "源码 开源 GitHub AGPL 原项目 "+appOriginName+" 插件开发文档 "+callForSources, func() { a.aboutLinks(k) })
}

// The about picture is the C over the clouds, aboutArtW wide, its disc's
// middle at aboutMarkX, aboutMarkY; the rings round it are painted.
const (
	aboutArtW, aboutArtH   = 660, 292
	aboutMarkX, aboutMarkY = 488, 136
)

var aboutArt = themed(aboutArtW, aboutArtH, func(dark bool) string {
	from, to := pick2(dark, "#c3b8ff", "#463d80"), pick2(dark, "#ff9fae", "#ef8a9e")
	back, front := pick2(dark, "#8f6699", "#fff5f7"), pick2(dark, "#6b5088", "#ffffff")
	const scale = 3.5
	return fmt.Sprintf(`<defs><linearGradient id="m" x1=".2" y1="0" x2=".7" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`, from, to) +
		fmt.Sprintf(`<g transform="translate(%.1f %.1f) scale(%.1f)"><path d="%s" fill="url(#m)"/></g>`,
			aboutMarkX-cloudmark.CX*scale, aboutMarkY-cloudmark.CY*scale, scale, markD()) +
		`<path d="M362 292V270A24 24 0 0 1 384 246A35 35 0 0 1 450 232A27 27 0 0 1 494 250A22 22 0 0 1 520 272V292Z" fill="` + back + `"/>` +
		`<path d="M470 292V282A21 21 0 0 1 492 262A31 31 0 0 1 551 250A40 40 0 0 1 626 246A26 26 0 0 1 660 262V292Z" fill="` + front + `"/>`
})

// aboutHero is the app, large: its name, whose it is, its version and how
// that stands, with the check for a newer one, and its C over the clouds.
// While it checks, a ring runs out from the C.
func (a *app) aboutHero(k *settingsKit) {
	panicStub()
}

// versionSaid is the version running and how it stands: a newer one found
// or put in, or, once a check has found none, that it is the newest. Under
// it, when it last looked.
func (a *app) versionSaid() (title, said string) {
	u, v := &a.update, appVersion()
	if last := a.settings.UpdateChecked; a.updates && last > 0 {
		said = commentTime(time.Unix(last, 0), time.Now())
		if strings.HasSuffix(said, "日") {
			said += " "
		}
		said += "检查过"
	}
	switch {
	case u.ready && u.up != nil:
		return u.up.Version + " 已装好", "现在是 " + v + "，下次打开软件时换新"
	case u.up != nil:
		return "有新版本 " + u.up.Version, "现在是 " + v
	case u.checking:
		return v, "正在检查更新…"
	case u.err != "":
		return v, "上次没能检查更新"
	case u.checked:
		return v + " 已是最新", said
	}
	return v, said
}

// updateRows are how the app updates itself.
func (a *app) updateRows(k *settingsKit) {
	s := &a.settings
	a.channelRow(k)
	k.row("提醒新版本", "每天检查一次是否有新版本", func() {
		k.toggle("update-checks", "提醒新版本", &s.UpdateChecks, false, nil)
	})
	// Installing in the background goes with the checks, which find what it
	// installs.
	k.sub("自动安装更新", "后台发现新版本时直接装好，下次打开软件时生效；手动检查仍会先问你", s.UpdateChecks, func() {
		k.toggle("update-downloads", "自动安装更新", &s.UpdateInstall, false, nil)
	})
	k.row("下载源", "自动：先连 GitHub，连不上再换镜像源；也可以固定用其中一个。无论从哪里下载，都会校验签名", func() {
		sources := updateSources()
		labels := make([]string, len(sources))
		chosen := sources[0].label
		for i, src := range sources {
			labels[i] = src.label
			if src.source == s.UpdateSource {
				chosen = src.label
			}
		}
		k.choose("update-source", "下载源", chosen, labels, func(i int) {
			s.UpdateSource = sources[i].source
			a.applyUpdateSource()
			a.changed()
		})
	})
}

// supportStrip is who has supported the app, some of their faces and how
// many, and the way to the page.
func (a *app) supportStrip(k *settingsKit) {
	panicStub()
}

// talkGroup is where to talk with the author and other listeners, as two
// cards side by side: the QQ group, and a message about a problem or an
// idea, which opens under them, with the logs to send with one.
func (a *app) talkGroup(k *settingsKit) {
	panicStub()
}

// aboutLinks are where the app's source is, the project it was made from,
// and how a plugin is made.
func (a *app) aboutLinks(k *settingsKit) {
	panicStub()
}
