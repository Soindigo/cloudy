package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// A title too long for its room slides, as players show one: it waits a
// moment at its start, slides left until its end shows, waits, and slides
// back. It does so a few times after it first shows, and again whenever the
// pointer comes over it, rather than for ever, which would keep the window
// drawing frames for nothing.

const (
	marqueeHold   = 2500 * time.Millisecond // at either end
	marqueeSpeed  = 32                      // DIPs a second
	marqueeRounds = 3                       // there and back, each time it starts
)

type marqueeState struct {
	text  string
	start time.Time
	hover bool
	slide time.Duration // how long it takes to cross, last it was laid out
}

// marqueeLine is text on one line in the room it is given, sliding when it
// does not fit. The box is what to place and size; the label is the text,
// for what flies from it.
func (a *app) marqueeLine(key, text string, size float32, weight int, spacing float32) (box, label ui.Element) {
	panicStub()
	var r0 ui.Element
	var r1 ui.Element
	return r0, r1
}

// marqueeAt is how far a title run too long for its room has slid at now,
// and either how long until it slides on or that it is sliding.
func (a *app) marqueeAt(s *marqueeState, now time.Time, run float32) (off float32, wait time.Duration, moving bool) {
	if run <= 1 {
		return 0, 0, false
	}
	slide := time.Duration(float64(run) / marqueeSpeed * float64(time.Second))
	s.slide = slide
	if a.marqueeDone(s, now) {
		return 0, 0, false
	}
	round := 2*marqueeHold + 2*slide
	t := now.Sub(s.start) % round
	switch {
	case t < marqueeHold:
		return 0, marqueeHold - t, false
	case t < marqueeHold+slide:
		return run * float32(easeInOut(float64(t-marqueeHold)/float64(slide))), 0, true
	case t < 2*marqueeHold+slide:
		return run, 2*marqueeHold + slide - t, false
	}
	return run * float32(1-easeInOut(float64(t-2*marqueeHold-slide)/float64(slide))), 0, true
}

// marqueeDone reports whether a title has slid its rounds.
func (a *app) marqueeDone(s *marqueeState, now time.Time) bool {
	return now.Sub(s.start) >= marqueeRounds*(2*marqueeHold+2*s.slide)
}

func easeInOut(t float64) float64 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}
