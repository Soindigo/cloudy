package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// The listener's past daily recommendations: the days NetEase still keeps,
// and the songs of the day picked among them.

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// historyDaily is what the page has of them: the days, the one picked, and
// the songs of the days fetched while the page was open.
type historyDaily struct {
	forUser int64 // the account the days are of
	asked   bool  // the days were asked for

	days    []string // newest first, YYYY-MM-DD
	note    string   // NetEase's words: how many it keeps, or why there are none
	daysErr string

	date    string // the day picked
	songs   []music.Track
	cache   map[string][]music.Track // the days answered this time
	err     string
	loading bool
	gen     int // bumped as another day is picked, to drop that day's answer
	scroll  ui.ScrollState
}

// The account's source's, through variables so tests answer without it.
var (
	historyDates = func() (*music.HistoryDays, error) {
		d := accountExtensions().Discover
		if d == nil {
			return nil, music.ErrUnsupported
		}
		ctx, cancel := sourceContext()
		defer cancel()
		return d.HistoryDates(ctx)
	}
	historySongs = func(date string) ([]music.Track, error) {
		d := accountExtensions().Discover
		if d == nil {
			return nil, music.ErrUnsupported
		}
		ctx, cancel := sourceContext()
		defer cancel()
		songs, err := d.HistoryDaily(ctx, date)
		music.FromSource(accountSource(), songs)
		return songs, err
	}
)

// loadHistoryDays asks for the days NetEase keeps of the listener's daily
// recommendations, and then for the newest of them, once per account.
func (a *app) loadHistoryDays() {
	if a.profile == nil {
		a.hist = historyDaily{}
		return
	}
	if a.hist.asked && a.hist.forUser == a.uid() {
		return
	}
	h := &a.hist
	*h = historyDaily{forUser: a.uid(), asked: true}
	gen := a.accountGen
	go func() {
		days, err := historyDates()
		a.post(func() {
			if gen != a.accountGen || h.forUser == 0 {
				return
			}
			if err != nil {
				h.daysErr = "历史日推加载失败"
				return
			}
			h.days = days.Dates
			h.note = days.Note
			if h.date == "" && len(h.days) > 0 {
				a.pickHistoryDay(h.days[0])
			}
		})
	}()
}

// pickHistoryDay shows the songs NetEase recommended on date, from the cache
// if the page has them, or asks for them. The songs of the day before stay
// until these come.
func (a *app) pickHistoryDay(date string) {
	h := &a.hist
	h.date, h.err = date, ""
	h.gen++
	gen := h.gen
	if songs, ok := h.cache[date]; ok {
		h.songs, h.loading = songs, false
		return
	}
	h.loading = true
	accountGen := a.accountGen
	go func() {
		songs, err := historySongs(date)
		a.post(func() {
			if gen != h.gen || accountGen != a.accountGen {
				return
			}
			h.loading = false
			if err != nil {
				h.err = "历史日推加载失败"
				return
			}
			h.cacheOf(date, withPrivileges(songs, a.privKnown))
		})
	}()
}

// cacheOf shows the songs of day, keeping them for the page.
func (h *historyDaily) cacheOf(day string, songs []music.Track) {
	if h.cache == nil {
		h.cache = make(map[string][]music.Track, len(h.days))
	}
	h.cache[day] = songs
	h.songs, h.loading = songs, false
}

// playHistory plays the songs of the day that can play, saying how many it
// left out.
func (a *app) playHistory(songs []music.Track, shuffled bool) {
	playable := make([]music.Track, 0, len(songs))
	for _, t := range songs {
		if !t.Unavailable {
			playable = append(playable, t)
		}
	}
	if len(playable) == 0 {
		a.say("history", "这些歌暂时都不能播放")
		return
	}
	if left := len(songs) - len(playable); left > 0 {
		a.say("history", fmt.Sprintf("有 %d 首暂时不能播放，已跳过", left))
	}
	a.playList(playable, shuffled)
}

// historyPage shows the days NetEase keeps of the past daily
// recommendations, and the songs of the one picked.
func (a *app) historyPage() {
	panicStub()
}

// historyNothing says why the day picked shows no songs, with a retry if it
// can be asked for again.
func (a *app) historyNothing(msg string, retry func()) {
	panicStub()
}

// dayWord names a day as the page shows it: 11/18, and its weekday.
func dayWord(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return fmt.Sprintf("%d/%d %s", int(t.Month()), t.Day(), weekdayShort(t))
}
