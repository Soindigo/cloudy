package app

import (
	"github.com/nya-owo/cloudy/internal/lyrics"
)

// plainLyrics shows lyrics without times, as a file's tags may carry them
// (lyrics.IsPlain): all of them alike, to scroll through, none lit and
// none followed, at size, centered when center.
func (a *app) plainLyrics(key string, lines []lyrics.Line, size float32, center bool) {
	panicStub()
}
