package app

import (
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"

	"github.com/nya-owo/cloudy/internal/music"
)

// 下载与缓存's picture is two shelves: the song cache as records on one, the
// images' as covers on the other, each as full as the cache is of the room
// it is given.

// shelfTints are the colors of what stands on the shelves.
var shelfTints = []style.Color{style.Hex("#e7a98b"), style.Hex("#8f86d8"), style.Hex("#6fa7c9"), style.Hex("#e8c06a"), style.Hex("#d9829a"), style.Hex("#7fb893"), style.Hex("#b98bd0"), style.Hex("#d8936a")}

func shelfTint(i int) style.Color { return shelfTints[(i*5+i/4)%len(shelfTints)] }

var (
	iconDir = strokeIcon(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2.500h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
)

// The shelves: how much stands on each, and how tall it is.
const (
	shelfRecords             = 48
	shelfCovers, shelfAcross = 54, 18
	shelfH                   = 118
)

// shelf is a cache on its shelf: what stands on it, what it comes to of its
// limit, that limit to choose, and 清除, which asks again.
func (k *settingsKit) shelf(key, label, tip string, used int64, limitMB int, records bool, limits []string, chosen int, pick func(i int), clear func()) {
	panicStub()
}

// pathChips is where the next song downloaded goes, a chip for each folder
// on the way and one for the file.
func (a *app) pathChips(k *settingsKit) {
	panicStub()
}

// settingsStoragePage is 下载与缓存: the caches on their shelves, where
// downloads go and as what, and the folders of local music.
func (a *app) settingsStoragePage(k *settingsKit) {
	s := &a.settings
	k.lead("", func() {
		labels, chosen := make([]string, len(cacheLimits)), 2
		for i, l := range cacheLimits {
			labels[i] = l.label
			if l.mb == s.CacheMB {
				chosen = i
			}
		}
		k.shelf("cache", "歌曲缓存", "听过的歌保存在本机，再听不用等也不耗流量；满了先删最久没听的，下载的歌不算在里面", a.cacheUsed, s.CacheMB, true, labels, chosen, func(i int) {
			s.CacheMB = cacheLimits[i].mb
			a.changed()
			a.applyCacheLimit()
		}, a.clearCache)
		if a.art.disk != nil {
			labels, chosen := make([]string, len(otherCacheLimits)), 2
			for i, l := range otherCacheLimits {
				labels[i] = l.label
				if l.mb == s.OtherCacheMB {
					chosen = i
				}
			}
			k.shelf("other-cache", "图片缓存", "专辑封面、头像等图片保存在本机，翻页和下次启动时不用重新下载", a.otherUsed, s.OtherCacheMB, false, labels, chosen, func(i int) {
				s.OtherCacheMB = otherCacheLimits[i].mb
				a.changed()
				a.applyOtherCacheLimit()
			}, a.clearOtherCache)
		}
		where := songCacheDir(s.CacheFolder)
		k.row("缓存位置", "缓存文件夹："+where+"；换位置时原来的缓存会被清除", func() {
			actions := []string{"在资源管理器中打开", "更改位置…"}
			if s.CacheFolder != "" {
				actions = append(actions, "恢复默认位置")
			}
			k.menu("cache-folder", "缓存文件夹", shortPath(where), actions, func(i int) {
				switch i {
				case 0:
					a.openCacheFolder()
				case 1:
					a.pickCacheFolder()
				case 2:
					a.setCacheFolder("")
				}
			})
		})
	})
	k.group("下载", func() {
		if !k.searching {
			a.pathChips(k)
		}
		a.downloadLayoutRows(k)
		if sourceExtensions(music.Ref{Source: music.NetEase}).Download != nil {
			k.row("下载音质", "可以和播放音质不同，只用于网易云的歌，其他音源的歌按各自的播放音质下载；无损、Hi-Res 与超清母带占用的空间大得多", func() {
				labels, needs := make([]string, len(downloadLevels)), make([]*music.Needs, len(downloadLevels))
				levels := levelsOf(music.NetEase)
				chosen := downloadLevels[0].label
				for i, d := range downloadLevels {
					labels[i] = d.label
					if at := slices.IndexFunc(levels, func(q music.Quality) bool { return q.ID == d.level }); at >= 0 {
						needs[i] = levels[at].Needs
					}
					if d.level == s.DownloadQuality {
						chosen = d.label
					}
				}
				k.chooseLevel("download-quality", "下载音质", chosen, labels, needs, func(i int) {
					s.DownloadQuality = downloadLevels[i].level
					a.changed()
				})
			})
		}
		folder := a.downloadFolder()
		k.row("存放位置", "下载文件夹："+folder+"\n歌名、歌手、封面和歌词会写进 MP3 和 FLAC；歌词另存一份同名的 .lrc", func() {
			k.menu("download-folder", "下载文件夹", shortPath(folder), []string{"在资源管理器中打开", "更改位置…"}, func(i int) {
				if i == 0 {
					a.openDownloadFolder()
				} else {
					a.pickDownloadFolder()
				}
			})
		})
	})
	a.localMusicGroup(k)
}

// localMusicGroup is the folders of local music, and what is done with
// their files.
func (a *app) localMusicGroup(k *settingsKit) {
	s := &a.settings
	k.group("本地音乐", func() {
		for _, dir := range s.LocalFolders {
			k.row(filepath.Base(dir), dir, func() {
				k.menu("local-"+dir, filepath.Base(dir), shortPath(dir), []string{"在资源管理器中打开", "从本地音乐移除"}, func(i int) {
					if i == 0 {
						mygo.Shell.OpenPath(dir)
					} else {
						a.removeLibraryFolder(dir)
					}
				})
			})
		}
		k.addRow("local-add", "添加文件夹", a.pickLibraryFolder)
		k.row("优先播放本地同名歌曲", "在线歌曲和本地音乐、下载文件夹里的文件歌名、歌手相同且时长相差 2 秒以内时，直接播放本地文件", func() {
			k.toggle("prefer-local", "优先播放本地同名歌曲", &s.PreferLocal, false, a.noteLocalFiles)
		})
		if canRegisterOpenWith {
			if a.openWithOn == nil {
				on := openWithRegistered()
				a.openWithOn = &on
			}
			k.row("用 Cloudy 打开音乐文件", "加入 MP3、FLAC 的「打开方式」；要设为默认播放器，请在系统的默认应用设置里选择 Cloudy", func() {
				value, first := "未加入", "加入打开方式"
				if *a.openWithOn {
					value, first = "已加入", "从打开方式移除"
				}
				k.menu("open-with", "用 Cloudy 打开音乐文件", value, []string{first, "系统默认应用设置"}, func(i int) {
					switch {
					case i == 1:
						mygo.Shell.OpenExternal("ms-settings:defaultapps")
						return
					case *a.openWithOn:
						if err := unregisterOpenWith(); err != nil {
							a.toast = "移除失败：" + err.Error()
						} else {
							a.toast = "已移除；如果 Cloudy 是默认播放器，请在系统的默认应用设置里换一个"
						}
					default:
						if err := registerOpenWith(); err != nil {
							a.toast = "添加失败：" + err.Error()
						} else {
							a.toast = "已添加：在音乐文件上右键「打开方式」就能选择 Cloudy"
						}
					}
					on := openWithRegistered()
					a.openWithOn = &on
				})
			})
		}
	})
}
