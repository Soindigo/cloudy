package app

import (
	"github.com/nya-owo/cloudy/internal/music"
)

// recentState is the songs played in Cloudy on this computer, as the
// 最近播放 page lists them: kept in history.json, as history.go does.
type recentState struct {
	played   []playedSong
	loaded   bool // whether history.json was read
	shown    []music.Track
	shownCur music.TrackKey
	tracks   []music.Track
	// sure is the 清空 button asked again, its next click clearing.
	sure bool
}

// recentPage lists the songs played on this computer, the one playing and
// then the latest first. It needs no account: the songs are this
// computer's own.
func (a *app) recentPage() {
	panicStub()
}
