package app

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/plugin"
)

// The settings' 插件 page (ui_settings_sources.go) has the plugins installed
// in a rack, the settings of the one chosen under it. Whatever adds a plugin, this page or a cloudy:// link, ends in one dialog over the app
// that says what it is and asks before it goes in.

var iconPuzzle = strokeIcon(`<path d="M9 4.5a2 2 0 0 1 4 0V6h3.5a1.5 1.5 0 0 1 1.5 1.5V11h-1.5a2 2 0 0 0 0 4H18v3.5a1.5 1.5 0 0 1-1.5 1.5H13v-1.5a2 2 0 0 0-4 0V20H5.5A1.5 1.5 0 0 1 4 18.5V15h1.5a2 2 0 0 0 0-4H4V7.5A1.5 1.5 0 0 1 5.5 6H9z"/>`)

// pluginView is what the plugin dialogs show between frames.
type pluginView struct {
	removing, clearLogin bool
	removeTarget         *plugin.Plugin
	detail               string            // the plugin chosen on the plugins' page
	drafts               map[string]string // plugin settings being typed
	adding               bool              // the dialog that adds a plugin is open
	repo                 string            // what is typed into it
	asked                bool              // it asked for something that hasn't answered yet
	confirm              bool              // the dialog that asks before installing is open
	// shown is the proposal the install dialog shows, kept while it fades
	// out after it was answered.
	shown *plugin.Pending
	said  error // the last error told, so it is told once
	// offer is the dialog that offers 1.x's listener the NetEase plugin;
	// oneClick, that the plugin fetched is to install without asking
	// again, as one click asked for it.
	offer, oneClick bool
	accounts        map[string]*pluginAccount // by plugin, who is signed in
	login           pluginLogin
	acting          map[string]bool // the actions under way, by their rows' keys
}

// pluginServiceNames say what each of the host's services lets a plugin do.
var pluginServiceNames = map[string]string{
	"secrets":     "在系统钥匙串里保存登录信息",
	"files":       "读取你选给它的文件",
	"playerState": "读取正在播放的歌和进度",
	"emit":        "向 Cloudy 发送通知",
	"audioClip":   "使用听歌识曲录下的片段",
}

// pluginRow opens the settings of one installed plugin.
func (a *app) pluginRow(k *settingsKit, p installedPlugin) {
	panicStub()
}

// showPlugin opens the plugins' page with plugin id chosen.
func (a *app) showPlugin(id string) {
	a.settingsView.tab = settingsPlugins
	a.settingsView.query = ""
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	a.settingsView.scroll[settingsPlugins] = ui.ScrollState{}
	a.choosePlugin(id)
}

// sourceStatePick is the switch itself, on the plugin's page and in the
// list of plugins.
func (a *app) sourceStatePick(k *settingsKit, p *plugin.Plugin, key string) {
	id := p.Info().ID
	states := []sourceState{stateOn, stateMatching, stateOff}
	labels := []string{"启用", "只用于匹配", "停用"}
	if !canMatch(p) {
		states, labels = []sourceState{stateOn, stateOff}, []string{"启用", "停用"}
	}
	i := max(0, slices.Index(states, sourceStateOf(id)))
	if k.pick(key, "音源", &i, labels...) {
		if err := a.setSourceState(id, states[i]); err != nil {
			a.say("plugin", pluginError(err))
		}
	}
}

// settingsPages are the pages of Cloudy's settings a plugin's setting may
// name to show on. The account's is not one: it is NetEase's own.
var settingsPages = map[string]settingsCategory{
	"playback": settingsPlayback, "nowPlaying": settingsNowPlaying, "lyrics": settingsLyrics,
	"appearance": settingsAppearance, "home": settingsHome, "storage": settingsStorage, "shortcuts": settingsShortcuts, "system": settingsSystem,
}

func ownPageSetting(st plugin.Setting) bool {
	_, elsewhere := settingsPages[st.Page]
	return !elsewhere
}

// pluginSettingsOn are those plugins put on one of Cloudy's pages, below
// Cloudy's own, each plugin's under its name.
func (a *app) pluginSettingsOn(k *settingsKit, page settingsCategory) {
	for _, item := range a.pluginList() {
		p := a.plugins.installed[item.Info.ID]
		if p == nil || !pluginActive(p) {
			continue
		}
		a.pluginSettingGroup(k, p, item.Info.Name, func(st plugin.Setting) bool {
			on, ok := settingsPages[st.Page]
			return ok && on == page
		})
	}
}

// pluginSettingGroup shows those of p's settings keep picks, as a group
// called title. Each value goes back through the plugin, which may refuse it.
func (a *app) pluginSettingGroup(k *settingsKit, p *plugin.Plugin, title string, keep func(plugin.Setting) bool) {
	panicStub()
}

// pluginAction is a button of the plugin's own, which says what came of it.
func (a *app) pluginAction(k *settingsKit, key string, p *plugin.Plugin, st plugin.Setting) {
	panicStub()
}

// pluginActionTime is how long an action may take, as a speed test does.
const pluginActionTime = 2 * time.Minute

// pluginFileSetting hands the plugin a file the listener picks, and shows the
// name of the last.
func (a *app) pluginFileSetting(k *settingsKit, key string, p *plugin.Plugin, st plugin.Setting, value string, set func(key, value string)) {
	pick := func() {
		path, err := chooseSettingFile(a.win, st)
		if err == nil && path != "" {
			err = a.setPluginFile(p.Info().ID, st.Key, path)
		}
		if err != nil {
			a.say("plugin", pluginError(err))
		}
	}
	if value == "" {
		k.button(key, "选择文件…", nil, !p.Can("setSetting"), false).OnClick(func() {
			pick()
		})
		return
	}
	k.menu(key, st.Label, value, []string{"选择其他文件…", "移除"}, func(i int) {
		if i == 0 {
			pick()
			return
		}
		set(st.Key, "")
	})
}

// chooseSettingFile asks for the file of a setting; tests replace it.
var chooseSettingFile = func(parent *mygo.Window, st plugin.Setting) (string, error) {
	o := mygo.OpenDialogOptions{Parent: parent, Title: st.Label}
	var exts []string
	for _, e := range st.Accept {
		if e = strings.TrimPrefix(e, "."); e != "" {
			exts = append(exts, e)
		}
	}
	if len(exts) > 0 {
		o.Filters = []mygo.FileFilter{{Name: st.Label, Extensions: exts}}
	}
	paths, err := mygo.Dialog.Open(o)
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// pluginTextSetting is typed into a draft and written on Enter or on
// leaving the field, so the plugin isn't asked about every keystroke.
func (a *app) pluginTextSetting(k *settingsKit, key string, st plugin.Setting, value string, set func(key, value string)) {
	panicStub()
}

// pluginSummary is what a plugin's row says as the pointer rests on its
// name: what it reaches and where it came from.
func pluginSummary(p installedPlugin) string {
	var parts []string
	if hosts := pluginHosts(p.Manifest); len(hosts) > 0 {
		parts = append(parts, "联网："+shortList(hosts, 3))
	}
	if progs := p.Permissions.Process; len(progs) > 0 {
		parts = append(parts, "运行程序："+shortList(progs, 2))
	}
	if len(parts) == 0 {
		return "不联网，也不运行程序"
	}
	return strings.Join(parts, "；")
}

// pluginHosts are the hosts m reaches, those of a setting by its name.
func pluginHosts(m plugin.Manifest) []string {
	hosts := slices.Clone(m.Permissions.Network)
	for i, h := range hosts {
		key, ok := plugin.SettingOf(h)
		if !ok {
			continue
		}
		for _, st := range m.Settings {
			if st.Key == key && st.Label != "" {
				key = st.Label
			}
		}
		hosts[i] = "你在“" + key + "”里填写的地址"
	}
	return hosts
}

// shortList names the first n of items, and how many more there are.
func shortList(items []string, n int) string {
	if len(items) <= n {
		return strings.Join(items, "、")
	}
	return fmt.Sprintf("%s 等 %d 个", strings.Join(items[:n], "、"), len(items))
}

// pluginError is err as the listener reads it.
func pluginError(err error) string {
	switch {
	case errors.Is(err, plugin.ErrNoRepo):
		return "GitHub 上没有这个公开仓库"
	case errors.Is(err, plugin.ErrLimited):
		return "GitHub 暂时限制了当前网络的访问，请过一小时再试，或换个网络"
	case errors.Is(err, fs.ErrNotExist):
		// A repository with no release has its source, not a plugin built
		// to install.
		return "没有找到可安装的插件：仓库需要发布一个带 plugin.json 和 index.js 的版本"
	case errors.Is(err, errPluginBusy):
		return "插件正在处理上一件事，请稍后再试"
	case errors.Is(err, plugin.ErrFileTooBig):
		return "文件太大，最多 4 MB"
	case errors.Is(err, plugin.ErrFileNotText):
		return "这不是文本文件，插件读不了"
	}
	msg := err.Error()
	if msg == "" {
		return "插件操作失败"
	}
	return "插件操作失败：" + msg
}

// pluginDialogs are the plugins' dialogs over the app: adding one and the
// question before installing it, and the word on what went wrong.
func (a *app) pluginDialogs() {
	v, m := &a.pluginUI, &a.plugins
	if m.err != nil && m.err != v.said && !m.busy {
		v.said = m.err
		if !v.adding {
			a.say("plugin", pluginError(m.err))
		}
	}
	if v.oneClick && !m.busy && (m.pending != nil || m.err != nil) {
		v.oneClick = false
		if p := m.pending; p != nil && p.Official && p.Manifest.ID == music.NetEase {
			a.answerPlugin(p, true)
		}
	}
	if m.pending != nil && v.shown != m.pending {
		v.shown, v.confirm, v.adding = m.pending, true, false
	}
	if v.confirm && m.pending != v.shown {
		v.confirm = false // answered, or taken away
	}
	a.pluginRemoveDialog()
	a.pluginAddDialog()
	a.pluginInstallDialog()
	a.netEaseOfferDialog()
}

// pluginAddDialog asks where the plugin is: a GitHub repository, or a zip
// or folder on this machine.
func (a *app) pluginAddDialog() {
	panicStub()
}

func (a *app) addPluginRepo() {
	v := &a.pluginUI
	if strings.TrimSpace(v.repo) == "" {
		return
	}
	if err := a.preparePluginRepo(strings.TrimSpace(v.repo)); err != nil {
		a.plugins.err, v.asked = err, true
		return
	}
	v.asked = true
}

// choosePluginPath asks for a plugin's zip, or its folder; tests replace it.
var choosePluginPath = func(parent *mygo.Window, folder bool) (string, error) {
	o := mygo.OpenDialogOptions{Parent: parent, Title: "选择插件", ButtonLabel: "安装", Directory: folder}
	if !folder {
		o.Filters = []mygo.FileFilter{{Name: "插件", Extensions: []string{"zip"}}}
	}
	paths, err := mygo.Dialog.Open(o)
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (a *app) addPluginFrom(folder bool) {
	path, err := choosePluginPath(a.win, folder)
	if err != nil || path == "" {
		return
	}
	v := &a.pluginUI
	if err := a.preparePluginPath(filepath.Clean(path)); err != nil {
		a.plugins.err = err
	}
	v.asked = true
}

// pluginInstallDialog says what the plugin downloaded is, where from, what
// it may reach, and installs it only when asked to.
func (a *app) pluginInstallDialog() {
	panicStub()
}

func (a *app) answerPlugin(p *plugin.Pending, accept bool) {
	a.pluginUI.confirm = false
	if err := a.confirmPlugin(p, accept); err != nil {
		a.say("plugin", pluginError(err))
	}
}

func pluginVersion(p *plugin.Pending) string {
	v := p.Manifest.Version
	if v == "" {
		v = p.Version
	}
	if v == "" {
		return ""
	}
	return "v" + strings.TrimPrefix(v, "v")
}

// pluginFacts are the install dialog's lines: what each says, and its
// value.
func pluginFacts(p *plugin.Pending) [][2]string {
	from := p.Path
	if p.Repo != "" {
		from = "github.com/" + p.Repo
	}
	sig := "官方签名"
	if !p.Official {
		sig = "未签名"
	}
	facts := [][2]string{{"来源", from}, {"大小", sizeText(p.Size)}, {"签名", sig}}
	net := "不联网"
	if hosts := pluginHosts(p.Manifest); len(hosts) > 0 {
		net = strings.Join(hosts, "、")
	}
	facts = append(facts, [2]string{"联网", net})
	if progs := p.Manifest.Permissions.Process; len(progs) > 0 {
		facts = append(facts, [2]string{"运行程序", strings.Join(progs, "、") + "（要你另外允许）"})
	}
	var can []string
	for _, s := range p.Manifest.Cloudy.Services {
		if n := pluginServiceNames[s]; n != "" {
			can = append(can, n)
		}
	}
	if len(can) > 0 {
		facts = append(facts, [2]string{"还可以", strings.Join(can, "；")})
	}
	return facts
}

func (a *app) pluginRemoveDialog() {
	panicStub()
}
