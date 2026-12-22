package app

import (
	"github.com/nya-owo/cloudy/internal/music"
)

// privateMediaLabel says what kind of thing a message shares.
func privateMediaLabel(m *music.MessageMedia) string {
	switch m.Kind {
	case "song":
		return "分享歌曲"
	case "playlist":
		return "分享歌单"
	case "album":
		return "分享专辑"
	}
	return "分享资源"
}

// privateSummary is msg in a line or two, as a conversation's latest.
func privateSummary(msg music.PrivateMessage) string {
	if msg.Sticker != nil {
		return "[表情]"
	}
	if m := msg.Media; m != nil {
		text := "[" + privateMediaLabel(m) + "]"
		if m.Title != "" {
			text += " " + m.Title
		}
		if msg.Text != "" {
			text += "\n" + msg.Text
		}
		return text
	}
	return msg.Text
}

func (a *app) privateMessageBubble(msg music.PrivateMessage, own bool) {
	panicStub()
}

func (a *app) privateMediaCover(media music.MessageMedia) {
	panicStub()
}
