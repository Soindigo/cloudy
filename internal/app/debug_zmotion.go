package app

import (
	"os"
)

// With NM_SCENE=motion, the app goes through what moves, for the frame log
// of MYGO_FRAME_STATS and the memory sampled outside: the sidebar's pages,
// playlists scrolled to their foot, the settings and their categories, the
// queue, the volume, a menu and the account menu, each a few times, then
// the home page left alone a minute. Marks on stderr tell where each part
// begins, with the Go heap. The same scene builds without the motion of
// 1.3.5-motion (sceneFrom), for A/B.
func init() {
	if os.Getenv("NM_SCENE") != "motion" {
		return
	}
	shotHook = func(a *app) {
		a.settings.path = "" // the listener's settings stay as they were
		go motionScene(a)
	}
}

func motionScene(a *app) {
	panicStub()
}
