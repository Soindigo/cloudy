package app

import (
	"os"
	"path/filepath"

	"github.com/nya-owo/cloudy/internal/plugin"
)

// Since 1.5.5 Cloudy has no music of its own: NetEase comes from its official
// plugin. A listener of 1.x is offered it once, in a dialog, at the first
// launch without it; until it is installed the home page offers it, to
// them and to a new listener alike.

// netEaseRepo is where the official NetEase plugin is released.
const netEaseRepo = "nya-owo/cloudy-netease"

// fetchNetEase downloads the official NetEase plugin's latest release into
// dir. An isolated profile takes it from the zip CLOUDY_NETEASE_PLUGIN
// names, when set, to try the install before the plugin is released.
var fetchNetEase = func(dir string) (*plugin.Pending, error) {
	if zip := os.Getenv("CLOUDY_NETEASE_PLUGIN"); isolatedProfile && filepath.IsAbs(zip) {
		return plugin.Open(zip, dir)
	}
	return plugin.Fetch(netEaseRepo, dir)
}

// noSource reports whether the plugins have loaded and none is NetEase's.
func (a *app) noSource() bool {
	if a.plugins.installed == nil {
		return false
	}
	_, err := sources.Of(accountRef(""))
	return err != nil
}

// offerNetEase opens the dialog that offers the plugin, once the plugins
// have loaded, to a listener of 1.x (whose settings were there before this
// launch) who has not been offered it yet.
func (a *app) offerNetEase() {
	if !a.noSource() || !a.settings.loaded || a.settings.NetEaseOffered {
		return
	}
	a.settings.NetEaseOffered = true
	// The board of the update, if up, says it among what is for now.
	if w := &a.whatsNew; w.open {
		w.plugin = true
	} else {
		a.pluginUI.offer = true
	}
	a.changed()
}

// installNetEase downloads the official NetEase plugin and installs it
// without asking again: what it is, its signature checked, is what the
// listener asked for in one click.
func (a *app) installNetEase() {
	v := &a.pluginUI
	if err := a.preparePlugin("", fetchNetEase); err != nil {
		a.say("plugin", pluginError(err))
		return
	}
	v.oneClick, v.offer = true, false
}

// installingNetEase reports whether the one click's download or install is
// still under way.
func (a *app) installingNetEase() bool {
	return a.pluginUI.oneClick || a.plugins.busy && a.plugins.installed != nil && a.noSource()
}

// netEaseOfferDialog tells a listener of 1.x where NetEase went, and
// installs it in one click.
func (a *app) netEaseOfferDialog() {
	panicStub()
}

// addSourcePage is the home page while there is no source: what Cloudy
// needs, and the official NetEase plugin to install in one click.
func (a *app) addSourcePage() {
	panicStub()
}
