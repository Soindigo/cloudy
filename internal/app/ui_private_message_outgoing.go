package app

import (
	"time"
)

type privateFailureVisual struct {
	icon, text, scale, rise, textRise, space float32
}

func privateFailureEntering(elapsed time.Duration, mode int) privateFailureVisual {
	icon := privateRowProgress(elapsed, 200*time.Millisecond)
	text := privateRowProgress(elapsed-40*time.Millisecond, 180*time.Millisecond)
	v := privateFailureVisual{icon: icon, text: text, scale: 1, space: max(icon, text)}
	if mode == motionFull {
		v.rise, v.textRise = 4*(1-icon), 3*(1-text)
		if elapsed < 140*time.Millisecond {
			v.scale = 0.75 + 0.33*privateRowProgress(elapsed, 140*time.Millisecond)
		} else {
			v.scale = 1.08 - 0.08*privateRowProgress(elapsed-140*time.Millisecond, 60*time.Millisecond)
		}
	}
	return v
}

func (out *privateOutgoing) failureVisual(mode int) privateFailureVisual {
	panicStub()
	var r0 privateFailureVisual
	return r0
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
func (a *app) privateOutgoingRow(out *privateOutgoing, history *trackListAt) {
	panicStub()
}
