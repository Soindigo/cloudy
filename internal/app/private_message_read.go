package app

type privateReadKey struct {
	message    privateMessageIdentity
	time       int64
	gen, epoch int
}

type privateReadState struct {
	confirmed      *privateMessageIdentity
	confirmedAt    int64
	confirmedAtIDs map[privateMessageIdentity]bool
	attempt        *privateReadKey
	attemptIDs     []privateMessageIdentity
	busy           bool
}

func (chat *privateChat) privateUnreadHistoryReady() bool {
	if chat.gapUntil > 0 {
		return false
	}
	return chat.unread == 0 || chat.serverUnreadAt == 0 ||
		len(chat.messages) > 0 && chat.messages[len(chat.messages)-1].Time >= chat.serverUnreadAt
}

func (a *app) privateChatReadReady(chat *privateChat) bool {
	return chat.privateUnreadHistoryReady() && !a.privateHasPendingTarget(chat.user.ID)
}

func (chat *privateChat) clearPrivateUnread() {
	chat.unread = 0
	chat.hasNewTail = false
	chat.unreadEstimated = false
	if len(chat.messages) > 0 {
		chat.readAt = max(chat.readAt, chat.messages[len(chat.messages)-1].Time)
	}
}

// Local badges clear on reading. A successful single-peer business ACK records
// the seen incoming identity separately, without relying on diagnostic counts.
func (a *app) markPrivateRead(chat *privateChat) {
	panicStub()
}

func (a *app) privateReadAnswered(account int, id string, key privateReadKey, err error) {
	if !a.privateRequestCurrent(account, key.epoch) {
		return
	}
	chat := a.dm.chats[id]
	if chat == nil || !chat.read.busy || chat.read.attempt == nil || *chat.read.attempt != key {
		return
	}
	chat.read.busy = false
	attemptIDs := chat.read.attemptIDs
	chat.read.attemptIDs = nil
	if err == nil {
		message := key.message
		chat.read.confirmed = &message
		if key.time > chat.read.confirmedAt || chat.read.confirmedAtIDs == nil {
			chat.read.confirmedAt = key.time
			chat.read.confirmedAtIDs = make(map[privateMessageIdentity]bool, max(1, len(attemptIDs)))
		}
		if key.time == chat.read.confirmedAt {
			chat.read.confirmedAtIDs[message] = true
			for _, mid := range attemptIDs {
				chat.read.confirmedAtIDs[mid] = true
			}
		}
		if key.time > 0 {
			chat.readAt = max(chat.readAt, key.time)
		}
	}
	// An old reply must never clear unread from a later incoming message.
}
