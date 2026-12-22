package app

import (
	"path/filepath"
	"strings"

	"github.com/nya-owo/cloudy/internal/music"
)

// The download layout's presets as the settings name them, in the order of
// download.FolderPresets and download.NamePresets, and 自定义 after them.
var (
	downloadFolderLabels = []string{"不分类", "歌手", "歌手 / 专辑", "专辑", "自定义"}
	downloadNameLabels   = []string{"歌手 - 歌名", "歌名 - 歌手", "曲目号 - 歌名", "歌名", "自定义"}
)

// downloadLayoutView is what the settings' layout rows hold between
// frames: which of the two the listener writes a template of.
type downloadLayoutView struct {
	customFolder, customName bool
}

// downloadLayoutSample is the song the settings show a path of.
var downloadLayoutSample = music.Track{
	Name: "晴天", Artists: []music.Artist{{Name: "周杰伦"}}, Album: music.Album{Name: "叶惠美"}, No: 3, Disc: 1,
}

// downloadLayoutRows are the settings of how downloads go in the download
// folder: in folders of their artist or album, and what they are called,
// a preset or a template of the listener's own (#83).
func (a *app) downloadLayoutRows(k *settingsKit) {
	panicStub()
}

// downloadLayoutSays is the file name row's description: where a song goes
// as the layout stands.
func (a *app) downloadLayoutSays() string {
	sample := a.downloadLayout().RelPath(downloadLayoutSample, "flac")
	sample = strings.ReplaceAll(sample, string(filepath.Separator), " / ")
	return "新下载的歌会存成 " + sample + "，已经下载的不会移动"
}
