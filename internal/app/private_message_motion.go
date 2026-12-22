package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// IDs are authoritative; ID-less messages use the merge's time/from/key
// identity, the key being the source's (a hash of the message for NetEase),
// which keeps UI keys bounded without putting message text in diagnostics.
type privateMessageIdentity struct {
	id, from, key string
	time          int64
	local         uint64
}

func privateMessageID(msg music.PrivateMessage) privateMessageIdentity {
	if msg.ID != "" {
		return privateMessageIdentity{id: msg.ID}
	}
	return privateMessageIdentity{time: msg.Time, from: msg.From.ID, key: msg.Key}
}

type privateSendReveal struct {
	before map[privateMessageIdentity]bool
	text   string
}

func newPrivateSendReveal(chat *privateChat, text string) *privateSendReveal {
	if !chat.loaded {
		return nil // an incomplete baseline cannot distinguish old messages
	}
	// A refresh in flight keeps its loaded baseline: the next Send may already
	// start while the previous Send's history confirmation is still pending.
	r := &privateSendReveal{before: map[privateMessageIdentity]bool{}, text: text}
	for _, msg := range chat.messages {
		r.before[privateMessageID(msg)] = true
	}
	for _, out := range chat.outgoing {
		if out.confirmed != nil {
			r.before[*out.confirmed] = true
		}
	}
	return r
}

func (r *privateSendReveal) confirmed(messages []music.PrivateMessage, self string, claimed map[privateMessageIdentity]bool) *privateMessageIdentity {
	if r == nil {
		return nil
	}
	var found *privateMessageIdentity
	for _, msg := range messages {
		key := privateMessageID(msg)
		if msg.From.ID != self || r.before[key] || claimed[key] || msg.Media != nil || msg.Sticker != nil {
			continue
		}
		if text := strings.TrimSpace(msg.EchoText); text == "" || text != strings.TrimSpace(r.text) {
			continue
		}
		if found != nil && *found != key {
			return nil // multiple matching outgoing messages are ambiguous
		}
		found = &key
	}
	return found
}

// Each strip has its own match in the window, even when both are visible.
type dmContactPillMatch struct{ stickers bool }

type privateRowEntrance struct {
	pending bool
	at      time.Time
	query   string
	order   map[privateMessageIdentity]int
}

func (in *privateRowEntrance) start(keys []privateMessageIdentity, at time.Time) {
	in.pending, in.at = false, at
	in.order = make(map[privateMessageIdentity]int, len(keys))
	for i, key := range keys {
		in.order[key] = i
	}
}

// Same ease-out cubic and rowStep/rowTime as playlist rowIn, without its route state.
func privateRowProgress(elapsed, duration time.Duration) float32 {
	t := 1 - clamp01(float32(elapsed)/float32(duration))
	return 1 - t*t*t
}

func (in *privateRowEntrance) progress(key privateMessageIdentity, mode int) float32 {
	panicStub()
	var r0 float32
	return r0
}

func (a *app) preparePrivateContactsIn(query string, keys []privateMessageIdentity, laidOut bool) {
	panicStub()
}

func (a *app) preparePrivateMessagesIn(chat *privateChat, historyReady bool) {
	panicStub()
}

func (a *app) privateEntranceStyle(e ui.Element, shown, rise float32) {
	panicStub()
}

func (a *app) privateMessageMotion(e ui.Element, chat *privateChat, msg music.PrivateMessage) {
	key := privateMessageID(msg)
	if in := chat.arriving[key]; in != nil {
		a.privateBubbleMotion(e, in, &chat.history)
		if in.done {
			delete(chat.arriving, key)
		}
		return
	}
	a.privateEntranceStyle(e, a.dm.messagesIn.progress(key, a.motion), 8)
}
