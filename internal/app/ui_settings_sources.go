package app

import (
	"hash/fnv"
	"unicode"

	"github.com/egoist/mygo/style"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/plugin"
)

// 插件's picture is a rack the plugins are plugged into as cartridges: all
// the way in while on, half while only for matching, out while off. The one
// chosen is set under it.

const (
	rackH     = 262
	rackFront = 84
	rackEdge  = 26
	rackGap   = 14
)

// cartridge is a plugin's in the rack: its color and the letter on it.
func cartridge(id, name string) (style.Color, string) {
	if id == music.NetEase {
		return style.Hex("#c8434d"), "云"
	}
	tints := []string{"#3f8f62", "#5a6fc4", "#a5743f", "#8a5aa8", "#3a8a94", "#b0578a"}
	h := fnv.New32a()
	h.Write([]byte(id))
	letter := "?"
	for _, r := range name {
		letter = string(unicode.ToUpper(r))
		break
	}
	return style.Hex(tints[h.Sum32()%uint32(len(tints))]), letter
}

// pluginName is what the settings call it.
func pluginName(info music.Info) string {
	if info.Name == "" {
		return info.ID
	}
	return info.Name
}

// stateLook is a plugin's state in the rack: its words, its light, and how
// far up out of it the cartridge stands.
func stateLook(p installedPlugin, dark bool) (words string, led style.Color, up float32) {
	switch state := sourceStateOf(p.Info.ID); {
	case state == stateOff:
		return "停用", style.Hex(pick2(dark, "#6c6879", "#a9a3ba")), 58
	case state == stateMatching:
		return "只用于匹配", style.Hex("#e8b04b"), 32
	case !p.Active:
		return "未启用", dangerColor, 32
	}
	return "启用", style.Hex("#58c777"), 6
}

// pluginRack is the rack, as many tiers as the plugins take, with a place
// for one more where a tier has it: with none, a row under them adds one. chosen is the plugin set under it.
func (a *app) pluginRack(k *settingsKit, list []installedPlugin, chosen string) (full bool) {
	panicStub()
	var r0 bool
	return r0
}

// cartridgeButton is a plugin's cartridge, which chooses it.
func (a *app) cartridgeButton(k *settingsKit, p installedPlugin, on bool) {
	panicStub()
}

// addCartridge is the empty place, which adds a plugin.
func (a *app) addCartridge(k *settingsKit) {
	panicStub()
}

// 账号's picture is the listener's own record: their picture its sleeve,
// the record out of it while they are signed in.
func (a *app) accountSleeve(k *settingsKit) {
	panicStub()
}

func (a *app) settingsAccountPage(k *settingsKit) {
	k.lead("", func() {
		words := "账号 登录 扫码登录 头像 昵称 退出登录 " + accountSourceName()
		if a.profile != nil {
			words += " " + a.profile.Name
		}
		k.block(words, func() { a.accountSleeve(k) })
		a.scrobbleRow(k)
	})
	var others []*plugin.Plugin
	for _, item := range a.pluginList() {
		if p := a.plugins.installed[item.Info.ID]; hasPluginAccount(p) {
			others = append(others, p)
		}
	}
	if len(others) == 0 {
		return
	}
	k.group("其他音源的账号", func() {
		for _, p := range others {
			a.pluginAccountRowAs(k, p, pluginName(p.Info()))
		}
	})
}

// choosePlugin has the settings show plugin id under the rack.
func (a *app) choosePlugin(id string) {
	a.pluginUI.detail = id
	if s := a.pluginUI.accounts[id]; s != nil {
		s.asked = false // asked again as it shows
	}
}

// chosenPlugin is the one shown under the rack: the first until another is
// chosen.
func (a *app) chosenPlugin(list []installedPlugin) (installedPlugin, bool) {
	for _, p := range list {
		if p.Info.ID == a.pluginUI.detail {
			return p, true
		}
	}
	if len(list) == 0 {
		return installedPlugin{}, false
	}
	return list[0], true
}

func (a *app) settingsPluginsPage(k *settingsKit) {
	panicStub()
}

// addPluginRow adds a plugin.
func (a *app) addPluginRow(k *settingsKit) {
	k.addRow("add-plugin", "添加插件…", func() { a.pluginUI.adding, a.pluginUI.asked = true, false })
}

// pluginDetails is the plugin chosen: how it runs, its account, version and
// where it came from.
func (a *app) pluginDetails(k *settingsKit, item installedPlugin) {
	panicStub()
}
