package app

import (
	"strings"
	"time"
)

func (a *app) privateMessagesPanel() {
	panicStub()
}

func (a *app) privateContacts(width float32) {
	panicStub()
}

func (a *app) privateChatBody() {
	panicStub()
}

func (a *app) privateChatContent(chat *privateChat) {
	panicStub()
}
func privateMessageTime(ms int64) string { return time.UnixMilli(ms).Format("01-02 15:04") }

func privateDisplayName(nickname string) string {
	if strings.TrimSpace(nickname) == "" {
		return "私信联系人"
	}
	return nickname
}
