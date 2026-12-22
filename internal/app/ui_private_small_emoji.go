package app

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

const (
	privateSmallEmojiTitle   = "多多西西"
	privateClassicEmojiTitle = "经典表情"
)

type messageEmoji struct {
	small, classic []string
	urls           map[string]string
	square         map[string]bool
	pattern        *regexp.Regexp
}

func privateEmojiSet(items []music.SmallEmoji) messageEmoji {
	set := messageEmoji{urls: map[string]string{}, square: map[string]bool{}}
	var names []string
	for _, item := range items {
		if item.Marker == "" || item.URL == "" {
			continue
		}
		set.urls[item.Marker] = item.URL
		names = append(names, regexp.QuoteMeta(item.Marker))
		if item.Classic {
			set.classic = append(set.classic, item.Marker)
			set.square[item.Marker] = true
		} else {
			set.small = append(set.small, item.Marker)
		}
	}
	if len(names) > 0 {
		set.pattern, _ = regexp.Compile(strings.Join(names, "|"))
	}
	return set
}

func (a *app) loadPrivateEmoji() {
	d := &a.dm
	if d.client == nil || d.emoji.urls != nil {
		return
	}
	client, ctx, account, epoch := d.client, d.ctx, a.accountGen, d.epoch
	go func() {
		items, err := client.Emoji(ctx)
		if err != nil {
			return
		}
		set := privateEmojiSet(items)
		a.post(func() {
			if a.privateRequestCurrent(account, epoch) {
				a.dm.emoji = set
			}
		})
	}()
}

func (a *app) privateSmallEmojiBitmap(marker string) *ui.Bitmap {
	return bitmap(a.art.get(a.dm.emoji.urls[marker], false))
}

func (a *app) privateMessageText(text string) {
	panicStub()
}
