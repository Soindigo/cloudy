package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// These load a page of a thread's comments, and like a comment or unlike
// it, with the Threads of the thread's source; tests replace them.
var (
	threadComments = func(source, thread string, offset, limit int) (page *music.CommentPage, err error) {
		err = sourceThreads(source, func(ctx context.Context, th music.Threads) (err error) {
			page, err = th.Comments(ctx, thread, offset, limit)
			if err == nil && page == nil {
				err = music.ErrUnavailable
			}
			return err
		})
		return page, err
	}
	likeComment = func(source, thread, id string, like bool) error {
		return sourceThreads(source, func(ctx context.Context, th music.Threads) error { return th.Like(ctx, thread, id, like) })
	}
)

// sourceThreads gives f the Threads of source, and a while.
func sourceThreads(source string, f func(context.Context, music.Threads) error) error {
	th := sourceExtensions(music.Ref{Source: source}).Threads
	if th == nil {
		return music.ErrUnsupported
	}
	ctx, cancel := sourceContext()
	defer cancel()
	return f(ctx, th)
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// commentState is the comments of a thread, the song's or episode's Now
// Playing shows, or those of what a page is about (ui_social.go): the hot
// ones, and the latest, loaded a page at a time as they scroll.
type commentState struct {
	track   music.TrackKey // the song, for Now Playing's
	source  string         // the source of the thread
	thread  string         // whose comments they are, as their source names it
	hot     []music.Comment
	latest  []music.Comment
	total   int
	more    bool
	loaded  bool
	loading bool
	err     string
	scroll  ui.ScrollState
	draft   commentDraft // the comment being written
	// newest shows the latest comments in place of the best: the
	// drawer's 精彩 / 最新. A thread with no best ones shows the latest.
	newest    bool
	swapped   bool           // the listener chose one or the other, which comes in
	scrollNew ui.ScrollState // where the latest are scrolled to
}

// commentViews are the drawer's two lists of comments.
var commentViews = []string{"精彩", "最新"}

// showsNewest reports whether the latest comments show, rather than the best.
func (cs *commentState) showsNewest() bool { return cs.newest || cs.loaded && len(cs.hot) == 0 }

// choosable reports whether there is a choice of best or latest to make.
func (cs *commentState) choosable() bool { return len(cs.hot) > 0 }

// showNewest shows the latest comments, or the best.
func (cs *commentState) showNewest(on bool) {
	if cs.newest != on {
		cs.newest, cs.swapped = on, true
	}
}

// commentPage is how many comments a page loads.
const commentPage = 30

// commentsFor makes the comments those of tr, loading their first page
// once it changed: Now Playing does it as it shows, for the count on the
// pane's tab.
func (a *app) commentsFor(tr *music.Track) *commentState {
	cs := &a.comments
	if cs.track != tr.Key() {
		*cs = commentState{track: tr.Key(), source: tr.Source, thread: tr.Thread}
		a.loadComments(cs)
	}
	return cs
}

// loadComments loads the next page of comments of cs.
func (a *app) loadComments(cs *commentState) {
	if cs.loading || !installedSource(cs.source) {
		return
	}
	source, thread, offset := cs.source, cs.thread, len(cs.latest)
	cs.loading, cs.err = true, ""
	go func() {
		page, err := threadComments(source, thread, offset, commentPage)
		a.post(func() {
			if cs.thread != thread {
				return
			}
			cs.loading = false
			if err != nil {
				cs.err = "评论加载失败"
				return
			}
			cs.loaded = true
			if offset == 0 {
				cs.hot = page.Hot
			}
			// New comments shift the pages: those already shown come again.
			seen := make(map[string]bool, len(cs.latest))
			for _, cm := range cs.latest {
				seen[cm.ID] = true
			}
			for _, cm := range page.Comments {
				if !seen[cm.ID] {
					cs.latest = append(cs.latest, cm)
				}
			}
			cs.total, cs.more = page.Total, page.More && len(page.Comments) > 0
		})
	}()
}

// commentsTab names the comments' pane, with how many there are.
func (a *app) commentsTab() string {
	if n := a.commentCount(); n > 0 {
		return "评论 " + count(n)
	}
	return "评论"
}

// commentCount is the count the comments' tab shows: the last song's
// while the next one's loads, so that it rolls from one to the other.
func (a *app) commentCount() int {
	switch cs := &a.comments; {
	case cs.loaded:
		a.tabCount = cs.total
	case cs.err != "":
		a.tabCount = 0
	}
	return a.tabCount
}

// rollLine is how far a character rolls, about a line of the tab's text.
const rollLine = 16

// rollCount is rollText in the size of the comments' count.
func rollCount(n func() int, text func() string, fg func() s.Color) { rollText(n, text, fg, 13) }

// rollText is text, which says n, its characters rolling to the new ones as
// n changes, as the wheels of a counter: up as it grows, down as it shrinks.
func rollText(n func() int, text func() string, fg func() s.Color, size float32) {
	n, text = now(n), now(text)
	was, dir := ui.Untrack(n), float32(1)
	type rolled struct {
		k  int // the slot's place from the right: the units are always the last
		ch rune
	}
	chars := func() []rolled {
		rs := []rune(ui.Untrack(text))
		out := make([]rolled, len(rs))
		for i, ch := range rs {
			out[i] = rolled{len(rs) - 1 - i, ch}
		}
		return out
	}
	slots := ui.NewSignalFunc(chars(), slices.Equal[[]rolled])
	shown := map[int]ui.Element{}
	turn := func(k int) ui.Animation {
		return ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.15}, Delay: time.Duration(k) * 30 * time.Millisecond}
	}
	follow(text, func(_, _ string) {
		if v := ui.Untrack(n); v != was {
			dir = 1
			if v < was {
				dir = -1
			}
			was = v
			for _, el := range shown {
				if el.Valid() {
					el.Style(s.Exit(s.Opacity(0), s.Y(-dir*rollLine)))
				}
			}
		}
		slots.Set(chars())
	})
	// Clipped to its line, a character leaves out of sight.
	ui.Row().Style(s.Overflow(s.ClipY)).Children(func() {
		ui.For(func() []int {
			ks := make([]int, len(slots.Get()))
			for i, r := range slots.Get() {
				ks[i] = r.k
			}
			return ks
		}, func(k int) int { return k }, func(k int) {
			slot := ui.Box()
			if k > 0 {
				slot.Style(s.Enter(s.Opacity(0), s.Collapse(true)), s.Exit(s.Opacity(0), s.Collapse(true)), ui.Animate(&ui.Transition{Animation: turn(k), Opacity: true, Size: true}))
			}
			slot.Children(func() {
				ui.For(func() []rune {
					for _, r := range slots.Get() {
						if r.k == k {
							return []rune{r.ch}
						}
					}
					return nil
				}, func(ch rune) rune { return ch }, func(ch rune) {
					shown[k] = ui.Text(string(ch)).Style(s.FontSize(size), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(now(fg)),
						s.Enter(s.Opacity(0), s.Y(dir*rollLine)), s.Exit(s.Opacity(0), s.Y(-dir*rollLine)),
						ui.Animate(&ui.Transition{Animation: turn(k), Colors: true, Opacity: true, Pose: true}))
				})
			})
		})
	})
}

// count formats a count as people in China read it, to a tenth of a 万.
func count(n int) string {
	if n >= 1e4 && n < 1e6 {
		return fmt.Sprintf("%.1f万", float64(n)/1e4)
	}
	return plays(float64(n))
}

type commentKey struct {
	hot bool
	id  string
}

// commentsPane lists the comments of cs: the hot ones, then the latest,
// which load on as they scroll into view.
// It is on the drawer, a pane that takes the theme (the user, 1.3.7-test.6),
// in the drawer's ink.
func (a *app) commentsPane(cs *commentState) {
	panicStub()
}

func commentHeading(title string) { commentHeadingIn(title, white) }

// commentHeadingIn is commentHeading in ink.
func commentHeadingIn(title string, ink style.Color) {
	// TODO(mygo 1.0): .TextColor(ink.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(title).Style(style.FontSize(13), style.FontWeight(700), style.TextColor(ink.Alpha(0.55)), style.LetterSpacing(0.2), style.Padding(18, 12, 6, 12))
}

// commentRow is a comment: who wrote it, what, and what it replies to,
// when, from where, and how many liked it, with a thumb to like it too.
func (a *app) commentRow(cs *commentState, cm *music.Comment, now time.Time) {
	ink := a.cmInk()
	row := ui.Row().Style(style.Padding(12), style.Gap(12), style.Radius(14), style.Align(style.Start))
	a.commentIn(row)
	row.Children(func() {
		a.avatar(cm.AvatarURL, 34, ink.Alpha(0.1))
		// Its words select by dragging, a word by a double click, and
		// copy (#488). Selectable text takes the right click into the
		// framework's menu, so it is there, with the whole comment.
		content := cm.Text
		// TODO(mygo 1.0): .SelectionColor(a.pal.accent.Alpha(0.32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.SelectionColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		words := ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6), style.SelectionColor(a.pal.accent.Alpha(0.32))).Selectable()
		words.ContextMenu(func(m *ui.Menu) {
			m.EditItems()
			m.Separator()
			m.Item("复制评论").OnClick(func() {
				copyText(content)
			})
		})
		words.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(ink.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cm.Author).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(ink.Alpha(0.6)), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
				ui.Spacer()
				a.commentDelete(cs, cm)
				// TODO(mygo 1.0): commentLike no longer takes a context: give the key to the element it makes with .Key
				a.commentLike(cs, cm)
			})
			// TODO(mygo 1.0): .TextColor(ink.Alpha(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(cm.Text).Style(style.FontSize(15), style.LineHeight(1.55), style.TextColor(ink.Alpha(0.92)))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(cm.Replied) > 0 {
				r := cm.Replied[0]
				if r.Text == "" {
					r.Text = "该评论已删除"
				}
				// TODO(mygo 1.0): .Background(ink.Alpha(0.07)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Padding(8, 12), style.Radius(14), style.Background(ink.Alpha(0.07))).Children(func() {
					ui.RichText(func() {
						ui.Text("@"+r.Author+"：").Style(style.TextColor(ink.Alpha(0.75)), style.FontWeight(600))
						ui.Text(r.Text).Style(style.TextColor(ink.Alpha(0.6)))
					}).Style(style.FontSize(13), style.LineHeight(1.5), style.MaxLines(3))
				})
			}
			meta := commentTime(time.UnixMilli(cm.Time), now)
			if loc := cm.Location; loc != "" {
				meta += " · " + loc
			}
			// TODO(mygo 1.0): .TextColor(ink.Alpha(0.38)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(meta).Style(style.FontSize(11.5), style.TextColor(ink.Alpha(0.38)))
		})
	})
}

// commentLike is a comment's thumb, with how many liked it, which likes it
// or unlikes it: in red once liked.
func (a *app) commentLike(cs *commentState, cm *music.Comment) {
	panicStub()
}

// toggleCommentLike likes a comment, or unlikes it, at once in the app and
// then with its source, which may refuse: it goes back then. Signed out,
// it asks the listener to sign in.
func (a *app) toggleCommentLike(cs *commentState, id string) {
	if a.profile == nil {
		a.openLogin()
		return
	}
	source, thread, like := cs.source, cs.thread, true
	if cm := cs.find(id); cm != nil {
		like = !cm.Liked
	}
	cs.setLiked(id, like)
	go func() {
		err := likeComment(source, thread, id, like)
		a.post(func() {
			if err != nil && cs.thread == thread {
				cs.setLiked(id, !like)
				a.toast = "操作失败，请稍后再试"
			}
		})
	}()
}

// find returns the comment id, hot or latest, or nil.
func (cs *commentState) find(id string) *music.Comment {
	for _, list := range [][]music.Comment{cs.hot, cs.latest} {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

// setLiked marks the comment id liked, or not, counting the listener in or
// out, both where it is hot and where it is latest.
func (cs *commentState) setLiked(id string, like bool) {
	for _, list := range [][]music.Comment{cs.hot, cs.latest} {
		for i := range list {
			if cm := &list[i]; cm.ID == id && cm.Liked != like {
				cm.Liked = like
				if like {
					cm.Likes++
				} else {
					cm.Likes = max(cm.Likes-1, 0)
				}
			}
		}
	}
}

// avatar shows a listener's picture, round, over empty while it loads.
func (a *app) avatar(url string, size float32, empty style.Color) {
	panicStub()
}

// commentTime says when a comment was written, as NetEase does: in
// minutes or hours while recent, then by the day.
func commentTime(t, now time.Time) string {
	d := now.Sub(t)
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d分钟前", int(d/time.Minute))
	case y1 == y2 && m1 == m2 && d1 == d2:
		return t.Format("15:04")
	case now.AddDate(0, 0, -1).Format("20060102") == t.Format("20060102"):
		return "昨天 " + t.Format("15:04")
	case y1 == y2:
		return fmt.Sprintf("%d月%d日", m1, d1)
	default:
		return fmt.Sprintf("%d年%d月%d日", y1, m1, d1)
	}
}
