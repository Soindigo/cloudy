package app

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// These ask the account's source for the podcasts the tab picks and the
// most popular, and those a listener made; tests replace them.
var (
	recommendedPodcasts = func() ([]music.Show, error) {
		return accountPodcasts(func(ctx context.Context, p music.Podcasts) ([]music.Show, error) { return p.Recommended(ctx) })
	}
	hotPodcasts = func(limit, offset int) (shows []music.Show, more bool, err error) {
		_, err = accountPodcasts(func(ctx context.Context, p music.Podcasts) ([]music.Show, error) {
			shows, more, err = p.Hot(ctx, limit, offset)
			return shows, err
		})
		return shows, more, err
	}
	createdPodcasts = func(uid int64) ([]music.Show, error) {
		return accountPodcasts(func(ctx context.Context, p music.Podcasts) ([]music.Show, error) {
			return p.Created(ctx, strconv.FormatInt(uid, 10))
		})
	}
)

// accountPodcasts asks the account's source's Podcasts with ask.
func accountPodcasts(ask func(context.Context, music.Podcasts) ([]music.Show, error)) ([]music.Show, error) {
	p := sourceExtensions(music.Ref{Source: publicSource("podcasts")}).Podcasts
	if p == nil {
		return nil, music.ErrUnsupported
	}
	ctx, cancel := sourceContext()
	defer cancel()
	return ask(ctx, p)
}

// programsPage is how many episodes to ask for at a time.
const programsPage = 30

// podcastData is what the app has of a podcast: what it is, and its
// episodes, the newest first, as far as they have loaded.
type podcastData struct {
	show        *music.Show
	loading     bool
	err         string
	episodes    []music.Track
	page        paged
	counting    bool         // its numbers are on their way, anew
	countedAt   time.Time    // when they last came
	subscribing bool         // a subscription or its end is on its way
	play        *playRequest // its card's play button waits for it to load
}

// Some sources can load a show independently of its episodes.
type podcastDetails interface {
	Detail(context.Context, string) (*music.Show, error)
}

// sourceShow loads a podcast, with the first page only for combined sources.
func sourceShow(ref music.Ref) (*music.ShowPage, error) {
	if details, ok := sourceExtensions(ref).Podcasts.(podcastDetails); ok {
		ctx, cancel := sourceContext()
		defer cancel()
		show, err := details.Detail(ctx, ref.ID)
		if err != nil {
			return nil, err
		}
		if show == nil || show.ID != ref.ID {
			return nil, music.ErrUnavailable
		}
		return &music.ShowPage{Show: *show}, nil
	}
	var page *music.ShowPage
	err := sourceCall(ref, func(ctx context.Context, src music.Source) (err error) {
		page, err = src.Show(ctx, ref.ID, 0)
		return err
	})
	if err != nil {
		return nil, err
	}
	if page == nil || page.Show.ID != ref.ID {
		return nil, music.ErrUnavailable
	}
	music.FromSource(ref.Source, page.Episodes)
	return page, nil
}

// sourceEpisodes are a page of a podcast's episodes from offset, from its
// source's Podcasts, or its show pages where it has none.
func sourceEpisodes(ref music.Ref, offset int) (episodes []music.Track, more bool, err error) {
	if pods := sourceExtensions(ref).Podcasts; pods != nil {
		ctx, cancel := sourceContext()
		defer cancel()
		page, err := pods.Episodes(ctx, ref.ID, programsPage, offset)
		if err != nil {
			return nil, false, err
		}
		episodes, more = page.Tracks, page.More
	} else {
		err = sourceCall(ref, func(ctx context.Context, src music.Source) error {
			page, err := src.Show(ctx, ref.ID, offset)
			if err == nil {
				episodes, more = page.Episodes, page.More
			}
			return err
		})
		if err != nil {
			return nil, false, err
		}
	}
	music.FromSource(ref.Source, episodes)
	return episodes, more, nil
}

func (a *app) loadPodcast(ref music.Ref) {
	if ref.IsZero() {
		return
	}
	d := a.podcasts[ref]
	if d == nil {
		d = &podcastData{}
		a.podcasts[ref] = d
	}
	_, separate := sourceExtensions(ref).Podcasts.(podcastDetails)
	if !d.page.loaded && (separate || d.show != nil) {
		a.loadPrograms(ref)
	}
	if d.show != nil {
		a.refreshPodcastCounts(d, ref)
		return
	}
	if d.loading {
		return
	}
	d.loading, d.err = true, ""
	if !separate {
		d.page.loading, d.page.err = true, ""
	}
	go func() {
		page, err := sourceShow(ref)
		a.post(func() {
			d.loading = false
			if !separate {
				d.page.loading = false
			}
			if err != nil {
				d.err, d.play = "播客加载失败", nil
				return
			}
			d.show, d.countedAt = &page.Show, time.Now()
			if separate {
				d.fillEpisodes(d.episodes)
				a.playLoaded(d)
				return
			}
			a.episodesLoaded(d, page.Episodes, page.More)
		})
	}()
}

// loadPrograms loads the next page of a podcast's episodes.
func (a *app) loadPrograms(ref music.Ref) {
	d := a.podcasts[ref]
	if d.page.loading {
		return
	}
	d.page.loading, d.page.err = true, ""
	offset := len(d.episodes)
	go func() {
		episodes, more, err := sourceEpisodes(ref, offset)
		a.post(func() {
			d.page.loading = false
			if err != nil {
				d.page.err, d.play = "节目加载失败", nil
				return
			}
			if _, ok := sourceExtensions(ref).Podcasts.(podcastDetails); ok {
				d.fillEpisodes(episodes)
			}
			a.episodesLoaded(d, episodes, more)
		})
	}()
}

// fillEpisodes supplies the show's defaults whichever request finished first.
func (d *podcastData) fillEpisodes(tracks []music.Track) {
	if d.show == nil {
		return
	}
	for i := range tracks {
		t := &tracks[i]
		t.Album.Name = cmp.Or(t.Album.Name, d.show.Name)
		t.Album.ImageURL = cmp.Or(t.Album.ImageURL, d.show.ImageURL)
		if len(t.Artists) == 0 && d.show.Publisher != "" {
			t.Artists = []music.Artist{{Name: d.show.Publisher}}
		}
	}
}

// episodesLoaded lists a page of a podcast's episodes after those loaded.
func (a *app) episodesLoaded(d *podcastData, episodes []music.Track, more bool) {
	d.episodes = append(d.episodes, episodes...)
	d.page.loaded, d.page.more = true, more && len(episodes) > 0
	// Which the listener likes, for their hearts.
	var ids []music.Ref
	for i := range episodes {
		if !heartless(&episodes[i]) {
			ids = append(ids, episodes[i].EpisodeRef())
		}
	}
	a.askProgramLikes(ids)
	a.playLoaded(d)
}

// playProgram plays the episodes loaded, from the one at i: those with
// audio to play.
func (a *app) playProgram(d *podcastData, i int) {
	var queue []music.Track
	at := 0
	for j := range d.episodes {
		if d.episodes[j].ID == "" {
			continue
		}
		if j <= i {
			at = len(queue)
		}
		queue = append(queue, d.episodes[j])
	}
	if len(queue) > 0 {
		a.pl.PlayQueue(queue, at)
	}
}

// playPodcast plays a podcast's episodes from the newest, from its card,
// once it and they have loaded.
func (a *app) playPodcast(ref music.Ref) {
	a.loadPodcast(ref)
	d := a.podcasts[ref]
	if d == nil {
		return
	}
	req := a.requestPlay()
	d.play = &req
	a.playLoaded(d)
}

// playLoaded plays a podcast its card asked to play, once it can, unless
// the listener chose something else meanwhile.
func (a *app) playLoaded(d *podcastData) {
	if d.play == nil || d.show == nil || !d.page.loaded {
		return
	}
	req := *d.play
	d.play = nil
	if a.acceptPlay(req) {
		a.playProgram(d, 0)
	}
}

// toggleSubscribe subscribes the listener to a podcast, or unsubscribes
// them, at once, going back if its source refuses. Signed out, it asks the
// listener to sign in.
func (a *app) toggleSubscribe(ref music.Ref, d *podcastData) {
	if d.show == nil || d.subscribing {
		return
	}
	if a.profile == nil {
		a.openLogin()
		return
	}
	show := d.show
	tab := a.podcastTab
	sub := !show.Subscribed
	show.Subscribed, d.subscribing = sub, true
	if sub {
		show.Subscribers++
	} else {
		show.Subscribers--
	}
	go func() {
		err := subscribeShow(ref, sub)
		a.post(func() {
			d.subscribing = false
			switch {
			case err != nil:
				show.Subscribed = !sub
				if sub {
					show.Subscribers--
				} else {
					show.Subscribers++
				}
				a.toast = "操作失败，请稍后再试"
				return
			case sub:
				a.say("subscribe", "已订阅")
			default:
				a.say("subscribe", "已取消订阅")
			}
			// The tab lists the account's podcasts.
			if ref.Source != accountSource() {
				return
			}
			if sub {
				tab.subscribed(*show)
			} else {
				tab.unsubscribed(show.ID)
			}
		})
	}()
}

// subscribeShow subscribes to the podcast ref at its source, or ends it;
// tests replace it.
var subscribeShow = func(ref music.Ref, on bool) error {
	return sourceCall(ref, func(ctx context.Context, src music.Source) error { return src.SubscribeShow(ctx, ref.ID, on) })
}

func (a *app) podcastPage() {
	panicStub()
}

// programRow is an episode in its podcast's list, which a click plays.
func (a *app) programRow(d *podcastData, i int, cur *music.Track) {
	panicStub()
}

// podcastRow is a podcast of the account's source in a list, opening its
// page.
func (a *app) podcastRow(pod *music.Show) {
	a.showTile(accountRef(pod.ID), pod.Name, pod.ImageURL, pod.Publisher, pod.Description, pod.EpisodeCount)
}

func (a *app) showTile(ref music.Ref, name, image, publisher, description string, count int) {
	panicStub()
}

// programPane is what the episode playing is about, in Now Playing, in
// place of a song's lyrics.
func (a *app) programPane(tr *music.Track) {
	ui.ScrollView().Key(tr.Key()).Style(style.Grow(1), style.Padding(4, 12, 48, 0)).Children(func() {
		desc := strings.TrimSpace(tr.Description)
		if desc == "" {
			desc = "这期节目没有简介"
		}
		ui.Text(desc).Style(style.FontSize(15), style.LineHeight(1.7), style.TextColor(white.Alpha(0.75)))
	})
}

// podcastTab is what the podcasts tab lists: the podcasts the listener
// subscribes to, NetEase's picks, and the most popular, as far as they have
// loaded.
type podcastTab struct {
	mine    []music.Show // those the listener made
	subs    []music.Show // the latest subscribed first
	picks   []music.Show
	hot     []music.Show
	hotPage paged
	hotAt   int // how far into NetEase's list the next page starts
	loading bool
	err     string
}

func (a *app) loadPodcastTab() {
	t := a.podcastTab
	if t.hotPage.loaded || t.loading {
		return
	}
	t.loading, t.err = true, ""
	signedIn := a.profile != nil && publicSource("podcasts") == accountSource()
	var uid int64
	if signedIn {
		uid = a.uid()
	}
	go func() {
		var subs, mine []music.Show
		if signedIn {
			subs, _ = subscribedPodcasts()
			mine, _ = createdPodcasts(uid)
		}
		picks, err1 := recommendedPodcasts()
		hot, more, err2 := hotPodcasts(programsPage, 0)
		a.post(func() {
			t.loading = false
			if err1 != nil && err2 != nil {
				t.err = "无法连接" + accountSourceName() + "，请检查网络"
				return
			}
			t.subs, t.picks, t.mine = subs, picks, mine
			t.addHot(hot)
			t.hotPage = paged{loaded: true, more: more && len(hot) > 0}
			if err2 != nil {
				t.hotPage.err = "热门播客加载失败"
			}
		})
	}()
}

// loadHotPodcasts loads the next page of the most popular podcasts.
func (a *app) loadHotPodcasts() {
	t := a.podcastTab
	if t.hotPage.loading {
		return
	}
	t.hotPage.loading, t.hotPage.err = true, ""
	offset := t.hotAt
	go func() {
		hot, more, err := hotPodcasts(programsPage, offset)
		a.post(func() {
			t.hotPage.loading = false
			if err != nil {
				t.hotPage.err = "热门播客加载失败"
				return
			}
			t.addHot(hot)
			t.hotPage.more = more && len(hot) > 0
		})
	}()
}

// addHot lists a page of the most popular podcasts after those listed,
// but those already listed: NetEase's pages overlap, a podcast often
// coming again a page or two later.
func (t *podcastTab) addHot(page []music.Show) {
	t.hotAt += len(page)
	for _, pod := range page {
		if !slices.ContainsFunc(t.hot, func(p music.Show) bool { return p.ID == pod.ID }) {
			t.hot = append(t.hot, pod)
		}
	}
}

// subscribed lists a podcast the listener just subscribed to first, once
// the tab has loaded what they subscribe to.
func (t *podcastTab) subscribed(pod music.Show) {
	if !t.hotPage.loaded {
		return
	}
	t.unsubscribed(pod.ID)
	t.subs = append([]music.Show{pod}, t.subs...)
}

// unsubscribed takes a podcast out of the listener's subscriptions.
func (t *podcastTab) unsubscribed(id string) {
	t.subs = slices.DeleteFunc(t.subs, func(p music.Show) bool { return p.ID == id })
}

func (a *app) podcastsPage() {
	panicStub()
}

// podcastCard is a podcast's cover over its name and, for those the
// listener subscribes to, its newest episode; for the others, why to
// listen.
func (a *app) podcastCard(pod *music.Show) {
	sub := cmp.Or(pod.LastEpisode, pod.Note, pod.Publisher)
	ref := music.Ref{Source: publicSource("podcasts"), ID: pod.ID}
	if a.coverCard(pod.Name, pod.ImageURL, pod.PlayCount, sub, func() { a.playPodcast(ref) }) {
		a.open(route{page: pagePodcast, ref: ref})
	}
}
