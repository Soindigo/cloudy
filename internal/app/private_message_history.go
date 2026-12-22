package app

import (
	"strings"
	"time"

	"github.com/nya-owo/cloudy/internal/music"
)

type privateHistoryKey struct {
	kind    uint8
	message privateMessageIdentity
	local   uint64
}

type privateHistoryEntry struct {
	key      privateHistoryKey
	message  int
	outgoing *privateOutgoing
	time     int64
}

const (
	privateHistoryMessage uint8 = iota
	privateHistoryTime
	privateHistoryOlder
	privateHistoryError
	privateHistoryEmpty
	privateHistoryEnd
	privateHistoryOutgoing
)

// Rows are data only. The framework measures and builds only visible UI rows.
func (chat *privateChat) prepareHistoryRows() {
	panicStub()
}

func (chat *privateChat) outgoingAliases() map[privateMessageIdentity]*privateOutgoing {
	aliases := map[privateMessageIdentity]*privateOutgoing{}
	for _, out := range chat.outgoing {
		if out.confirmed != nil {
			aliases[*out.confirmed] = out
		}
	}
	chat.associateOutgoingRows(aliases)
	return aliases
}

// Presentation-only pairs conserve visible send counts without asserting an ACK.
// Keep established pairs as history grows; each server identity owns at most
// one local row, whose pending/failure state and stable key stay intact.
func (chat *privateChat) associateOutgoingRows(aliases map[privateMessageIdentity]*privateOutgoing) {
	eligible := func(out *privateOutgoing, msg music.PrivateMessage) bool {
		id := privateMessageID(msg)
		delta := msg.Time - out.message.Time
		return out.message.From.ID != "" && msg.From.ID == out.message.From.ID &&
			delta >= 0 && delta <= (30*time.Second).Milliseconds() &&
			(out.snapshot == nil || !out.snapshot.before[id]) && msg.Media == nil && msg.Sticker == nil &&
			strings.TrimSpace(msg.Text) == strings.TrimSpace(out.message.Text)
	}
	paired := map[*privateOutgoing]bool{}
	for _, out := range aliases {
		paired[out] = true
	}
	for _, out := range chat.outgoing {
		if out.confirmed != nil || out.visual == nil {
			continue
		}
		for _, msg := range chat.messages {
			id := privateMessageID(msg)
			if id == *out.visual && aliases[id] == nil && eligible(out, msg) {
				aliases[id], paired[out] = out, true
				break
			}
		}
	}
	for _, msg := range chat.messages {
		id := privateMessageID(msg)
		if aliases[id] != nil {
			continue
		}
		for _, out := range chat.outgoing {
			if !paired[out] && out.confirmed == nil && eligible(out, msg) {
				out.visual = &id
				aliases[id], paired[out] = out, true
				break
			}
		}
	}
}
