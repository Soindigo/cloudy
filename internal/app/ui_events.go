package app

import (
	"github.com/nya-owo/cloudy/internal/music"
)

// artistEvents lists what an artist posted, a page at a time.
func (a *app) artistEvents(ref music.Ref, d *artistData) {
	panicStub()
}

// event is a post: who posted it, when, what it says, its pictures and
// what it shares, which opens its page at source.
func (a *app) event(source string, e *music.Event) {
	panicStub()
}

// shared is what an event shares, as a card that opens its page, if it
// has one.
func (a *app) shared(name, sub, pic string, r route) {
	panicStub()
}
