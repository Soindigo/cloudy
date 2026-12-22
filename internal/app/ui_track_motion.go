package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

type trackRowLayout struct {
	route     route
	first     *music.Track
	rows      int
	keys      []any
	positions []float32
}

// Cache the identities and content positions, rather than rebuilding a
// map of a long favorite list on every animation frame.
func (a *app) movingTrackRows(tracks []music.Track, items []int, groups []albumGroup, rows int) []float32 {
	panicStub()
	var r0 []float32
	return r0
}

type trackRowPlace struct {
	top      float32
	revision int
}

// A surviving song keeps its old visual position, then slides into the gap
// left by an unlike. A later edit can retarget an unfinished move. part is
// how far it stands aside for a song dragged past it: let go there, the rows
// are where they stood aside to already.
func (a *app) trackRowShift(row ui.Element, top, part float32) float32 {
	panicStub()
	var r0 float32
	return r0
}
