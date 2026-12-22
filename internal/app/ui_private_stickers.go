package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

var iconPrivateSmile = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M8 14a4 4 0 0 0 8 0M9 10h.01M15 10h.01"/>`)

const (
	privateStickerPanelWidth   = 350
	privateStickerPanelPadding = 12
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
type privateStickerPicker struct {
	open, loading               bool
	groupsLoading, groupsLoaded bool
	groupsErr                   string
	groups                      []music.StickerGroup
	pages                       map[string]music.StickerPage
	pageRequests                map[string]privateStickerPageRequest
	group, err                  string
	page                        music.StickerPage
	pageGroup                   string // The group on screen can lag behind the requested group.
	scroll                      ui.ScrollState
	emoji, smallEmoji, classic  bool
	emojiCaret                  *int
}

func privateFavoriteStickerGroup(id string) bool {
	return id == "1" || id == "-2"
}

func privateStickerGroupName(group music.StickerGroup) string {
	if group.Name == "" {
		return "表情"
	}
	return group.Name
}

func (p *privateStickerPicker) title() string {
	if p.smallEmoji {
		return privateSmallEmojiTitle
	}
	if p.classic {
		return privateClassicEmojiTitle
	}
	if p.emoji {
		return "Emoji"
	}
	for _, group := range p.groups {
		if group.ID == p.group {
			return privateStickerGroupName(group)
		}
	}
	return "表情"
}

func (a *app) privateStickerButton(chat *privateChat, ink paneInk) {
	panicStub()
}

func (a *app) privateStickerTile(chat *privateChat, sticker music.Sticker, passive bool, ink paneInk) {
	panicStub()
}

func (a *app) privateStickerTabs(ink paneInk) {
	panicStub()
}

func (a *app) privateStickerTabBitmap(id string) (*ui.Bitmap, string) {
	page, visited := a.dm.stickers.pages[id]
	if !visited {
		return nil, "封面等待贴图加载"
	}
	for _, sticker := range page.Items {
		// The page may outlive its artwork in the shared cache.
		art, _ := a.privateStickerArtwork(sticker, false)
		if bmp := bitmap(art); bmp != nil {
			return bmp, ""
		}
		if art == nil {
			return nil, "封面等待贴图加载"
		}
	}
	return nil, "封面暂不可用"
}

func (a *app) privateStickerArtwork(sticker music.Sticker, animate bool) (*artwork, string) {
	src := sticker.URL
	art := a.privateStickerGet(src, animate)
	if art != nil && art.failed && sticker.AlternateURL != "" {
		src = sticker.AlternateURL
		art = a.privateStickerGet(src, animate)
	}
	return art, src
}

// privateStickerGet asks the cover cache for a sticker and notes it, so
// that closing the messages lets go of every sticker they loaded.
func (a *app) privateStickerGet(src string, animate bool) *artwork {
	key := src
	if animate {
		key += "#sticker" // as getArtwork keys it
	}
	if a.dm.stickerArt == nil {
		a.dm.stickerArt = map[string]bool{}
	}
	a.dm.stickerArt[key] = true
	return a.art.getSticker(src, animate)
}

// Return the same official image URL the picker is showing.
func (a *app) privateStickerImage(sticker music.Sticker, size float32, animate bool) string {
	panicStub()
	var r0 string
	return r0
}

// Use the server history row for a sent sticker, so it only enters once.
func (a *app) sendPrivateSticker(chat *privateChat, sticker music.Sticker, at time.Time) {
	d := &a.dm
	id := chat.user.ID
	if !d.open || d.selected != id || chat.sending {
		return
	}
	d.stickers.open, chat.sending = false, true
	account, epoch, ctx, client := a.accountGen, d.epoch, d.ctx, d.client
	go func() {
		err := client.Send(ctx, id, music.Outgoing{Kind: "sticker", Sticker: &sticker})
		a.post(func() { a.privateStickerAnswered(account, epoch, id, err) })
	}()
}

func (a *app) privateStickerAnswered(account, epoch int, id string, err error) {
	if !a.privateRequestCurrent(account, epoch) {
		return
	}
	chat := a.dm.chats[id]
	chat.sending = false
	if err != nil {
		if !privateSendUncertain(err) {
			a.toast = "表情发送失败"
			return
		}
		a.toast = "表情发送结果待确认，请勿重复发送"
	}
	a.refreshPrivateAfterSend(chat)
}
