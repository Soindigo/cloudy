package app

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"

	"github.com/nya-owo/cloudy/internal/music"
)

// loginState is a QR code login under way.
type loginState struct {
	open     bool
	gen      int    // counts logins, to stop the polls of closed ones
	pick     string // the source the window shows (ui_login_window.go)
	leaving  bool   // signing out is asked about
	code     *qr.Code
	scanned  bool // someone scanned the code, and confirms on their phone
	scanner  string
	avatar   string
	err      string
	finished bool

	// cookie is the other way in, for those with no phone app to scan
	// with: a session cookie pasted from a browser.
	cookie     bool
	cookieText string
	cookieBusy bool
	cookieErr  string
}

// boot signs in with the session in the keychain, if any, then loads the
// home page for whoever is listening.
func (a *app) boot() {
	a.homeLoading = true
	gen := a.accountGen
	go func() {
		var prof *music.Account
		if _, err := sources.Of(accountRef("")); err == nil {
			prof = accountAtBoot()
		}
		a.post(func() {
			a.plugins.mainSwitching = false
			if gen == a.accountGen {
				a.signedIn(prof)
			}
		})
	}()
}

// nextLogin ends the login so far: what was asked for it comes to nothing,
// and what it still sends stops.
func (a *app) nextLogin() {
	a.accountGen++
	if a.loginDone != nil {
		close(a.loginDone)
		a.loginDone = nil
	}
}

// loginEnds is closed once another login takes the place of this one.
func (a *app) loginEnds() <-chan struct{} {
	if a.loginDone == nil {
		a.loginDone = make(chan struct{})
	}
	return a.loginDone
}

// signedIn shows what is personal to prof, or to nobody.
func (a *app) signedIn(prof *music.Account) {
	a.nextLogin()
	a.privKnown, a.privAsked = nil, nil
	a.recent.invalidate()
	a.resetPrivateMessages()
	for _, e := range a.likeEdits {
		if e.timer != nil {
			e.timer.Stop()
		}
	}
	a.likeNext = time.Time{}
	a.trackLayout = trackRowLayout{}
	a.cancelRadioStart()
	a.profile = prof
	accountUID.Store(a.uid())
	if prof != nil {
		mainAccountID.Store(&prof.ID)
	} else {
		mainAccountID.Store(nil)
	}
	a.togetherSignedIn(prof)
	a.mineSidebar = mineSidebar{}
	a.loadMemberships(prof)
	// Playback picks up where it was left, once the session that lets
	// the listener play their songs is back.
	a.restoreSession()
	a.restoreDownloadQueue()
	a.uploadsFor(prof)
	a.mine, a.saved, a.recPlaylists, a.daily, a.liked = nil, nil, nil, nil, nil
	a.likeEdits, a.redCounts, a.playlistAt = nil, nil, nil
	a.orderEdits = nil
	a.likeRevision++
	a.likeBatches = 0
	a.librarySync = librarySync{}
	a.style = styleState{}
	a.radar = radarState{open: a.radar.open}
	a.myAlbums, a.myAlbumsErr, a.myAlbumsBusy = nil, "", false
	a.cloud = cloudState{}
	a.likedPrograms, a.askedPrograms = nil, nil
	// What the listener may play, and follows, changed: load the pages
	// again.
	a.playlists = map[music.Ref]*music.Playlist{}
	a.loadingPl = map[music.Ref]bool{}
	a.plErr = map[music.Ref]string{}
	a.artists, a.albums, a.users, a.podcasts = map[music.Ref]*artistData{}, map[music.Ref]*albumData{}, map[music.Ref]*userData{}, map[music.Ref]*podcastData{}
	a.podcastTab = &podcastTab{}
	a.searches = map[route]*searchData{}
	a.load(a.route)
	a.loadHome()
	if prof == nil {
		return
	}
	a.refreshLibrary(time.Now())
	a.loadMyAlbums()
}

func (a *app) openLogin() {
	if !installedSource(accountSource()) {
		if first := a.loginSources(); len(first) > 0 {
			a.openLoginFor(first[0].id)
			return
		}
		a.open(route{page: pageHome})
		return
	}
	if a.signsInAsPlugin(accountSource()) {
		a.openLoginFor(accountSource())
		return
	}
	a.closePrivateMessages()
	a.login = loginState{open: true, gen: a.login.gen + 1, pick: accountSource()}
	gen := a.login.gen
	ctx, cancel := context.WithCancel(context.Background())
	go a.watchLogin(ctx, cancel, gen)
	go func() {
		defer cancel()
		src, err := sources.Of(accountRef(""))
		var prof *music.Account
		if err == nil {
			prof, err = src.SignIn(ctx, func(p music.SignInPrompt) {
				var code *qr.Code
				if p.QR != "" {
					code, _ = qr.Encode(p.QR, qr.Q)
				}
				a.post(func() {
					l := &a.login
					if gen != l.gen || !l.open {
						return
					}
					switch {
					case code != nil:
						l.code = code
					case p.QR == "":
						l.scanned = true
						if p.Name != "" {
							l.scanner, l.avatar = p.Name, p.Avatar
						}
					}
				})
			})
		}
		if ctx.Err() != nil {
			return
		}
		a.post(func() {
			l := &a.login
			if gen != l.gen || !l.open {
				return
			}
			switch {
			case err == nil:
				l.finished = true
				a.signedIn(prof)
				if prof != nil {
					a.pickUp(a.uid())
				}
				if !a.loginWentThrough(music.NetEase, prof) {
					a.closeLoginSoon(gen)
				}
			case l.code == nil:
				l.err = "无法获取二维码，请检查网络"
				if why := cmp.Or(refusal(err), netTrouble(err)); why != "" {
					l.err += "（" + why + "）"
				}
			default:
				l.err = cmp.Or(refusal(err), "登录失败，请稍后再试")
			}
		})
	}()
}

// watchLogin stops the login gen once its dialog closes, or another takes
// its place, looking every two seconds as the code is polled.
func (a *app) watchLogin(ctx context.Context, cancel func(), gen int) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
		a.post(func() {
			if gen != a.login.gen || !a.login.open || a.login.pick != accountSource() {
				cancel()
			}
		})
	}
}

// closeLoginSoon closes the dialog a moment after it showed the welcome.
func (a *app) closeLoginSoon(gen int) {
	go func() {
		time.Sleep(1200 * time.Millisecond)
		a.post(func() {
			if gen == a.login.gen {
				a.login.open = false
			}
		})
	}()
}

func (a *app) signOut() {
	a.login.gen++
	// First, so that what signedIn(nil) loads is nobody's.
	if src, err := sources.Of(accountRef("")); err == nil {
		src.SignOut(context.Background())
	}
	a.signedIn(nil)
}

// askSignOut asks before signing out: next to the listener's own page in the
// account menu, it was easy to press by mistake.
func (a *app) askSignOut() {
	a.signingOut = true
	a.redraw()
}

// signOutDialog asks whether to sign out.
func (a *app) signOutDialog() {
	panicStub()
}

// neteaseLogin is NetEase's side of the login window: the QR code to scan
// with its app on a phone.
func (a *app) neteaseLogin(panel ui.Element) {
	panicStub()
}

// cookieLogin is the other face of the login dialog: a field for the
// MUSIC_U cookie of a browser signed in at music.163.com.
func (a *app) cookieLogin(panel ui.Element) {
	panicStub()
}

// importCookie signs in with the cookie in the login dialog, off the frame.
func (a *app) importCookie() {
	l := &a.login
	if l.cookieBusy || strings.TrimSpace(l.cookieText) == "" {
		return
	}
	l.cookieBusy, l.cookieErr = true, ""
	gen, text := l.gen, l.cookieText
	go func() {
		prof, err := cookieSignIn(text)
		a.post(func() {
			l := &a.login
			if gen != l.gen {
				return
			}
			l.cookieBusy = false
			switch {
			case errors.Is(err, music.ErrSignIn):
				l.cookieErr = cmp.Or(refusal(err), "Cookie 无效或已过期，请重新复制 MUSIC_U")
			case prof == nil:
				l.cookieErr = "无法验证 Cookie，请检查网络"
			default:
				// Signed in, even if the keychain would not keep the session:
				// then it lasts until the app quits.
				l.cookieText, l.finished = "", true
				l.scanner, l.avatar = prof.Name, prof.ImageURL
				a.signedIn(prof)
				a.pickUp(neteaseNum(prof.ID))
				if !a.loginWentThrough(music.NetEase, prof) {
					a.closeLoginSoon(gen)
				}
			}
		})
	}()
}

// textLink is a line of small words that does something when clicked,
// underlined under the pointer.
func textLink(label string, fg s.Color) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// drawQR draws a QR code in r, as crisp squares on white, inside a quiet
// zone of pad.
func drawQR(p *ui.Painter, r ui.Rect, code *qr.Code, pad float32) {
	n := code.Size
	cell := (min(r.W, r.H) - 2*pad) / float32(n)
	x0 := r.X + (r.W-cell*float32(n))/2
	y0 := r.Y + (r.H-cell*float32(n))/2
	ink := s.Hex("#141416")
	for y := range n {
		for x := range n {
			if code.Black(x, y) {
				// A hair larger, so neighbors join without seams.
				p.Fill(ui.Rect{X: x0 + float32(x)*cell, Y: y0 + float32(y)*cell, W: cell + 0.3, H: cell + 0.3}, ink, 0)
			}
		}
	}
}

// uid is the number of the listener signed in, as Cloudy's own files key
// them: NetEase's own at NetEase, one made of their ID at another main
// source (accountKey); 0 signed out.
func (a *app) uid() int64 {
	if a.profile == nil {
		return 0
	}
	if src := accountSource(); src != music.NetEase {
		return accountKey(src, a.profile.ID)
	}
	return neteaseNum(a.profile.ID)
}

func (a *app) profileName() string {
	if a.profile == nil {
		return ""
	}
	return a.profile.Name
}

// accountRow sits at the foot of the sidebar: who is signed in, with a
// dropdown to open their page or the settings or sign out, or a way to
// sign in.
func (a *app) accountRow() {
	panicStub()
}

// accountRowContent is what the account row shows: the listener's avatar
// and name, and that it opens a menu.
func (a *app) accountRowContent(prof *music.Account) {
	p := a.pal
	a.accountSlot(func() { a.avatar(prof.ImageURL, 26, p.press) })
	ui.Text(prof.Name).Style(s.FontSize(13), s.FontWeight(600), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
	if len(a.vip) > 0 {
		memberTag(a.vip[0], true)
	}
	ui.Box().Style(s.Grow(1))
	// TODO(mygo 1.0): .TextColor(p.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Icon(iconUpDown).Style(s.Width(13), s.Height(13), s.TextColor(p.faint))
}

// accountItems are the rows of the account menu: the listener's own page,
// their messages and the settings, then signing out. Only an open menu
// takes clicks, not one going away.
func (a *app) accountItems(open bool) {
	panicStub()
}

// menuItem is an item of a dropdown: an icon, its label, and the shortcut
// that does the same, if any.
func (a *app) menuItem(icon *ui.SVG, label, shortcut string) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// myPlaylists lists the listener's playlists under a header that opens
// and closes them: those they made, if mine, with a button to make one
// and a menu to rename them, or else with a menu to unsave them.
func (a *app) myPlaylists(title string, lists []music.Playlist, mine bool, collapsed *bool) {
	panicStub()
}

// playlistRows lists playlists in the sidebar.
func (a *app) playlistRows(lists []music.Playlist, mine bool) {
	for i := range lists {
		a.playlistRow(&lists[i], mine, false)
	}
}

func (a *app) playlistRow(pl *music.Playlist, mine, sortable bool) {
	if !sortable {
		a.playlistButton(pl, mine, false)
		return
	}
	// TODO(mygo 1.0): .Height(a.side().row) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Key(pl.ID).Style(s.Height(a.side().row)).Children(func() {
		a.minePlaylistGrip(pl, a.playlistButton(pl, mine, true))
	})
}

// playlistButton is a playlist's row in the sidebar, room kept at its end
// for the grip of one that can be dragged (sortable).
func (a *app) playlistButton(pl *music.Playlist, mine, sortable bool) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// bootRetries is how long, and how often, the session in the keychain is
// tried again while NetEase cannot be reached: started at login, the app
// opens before the network is up, and a first failed try showed the
// listener signed out at every boot. Tests shorten it.
var bootRetries = struct {
	every time.Duration
	tries int
}{3 * time.Second, 40}

// accountAtBoot returns who the source's session belongs to, asking again
// while the network is not up yet, or nil once the source says nobody is
// signed in or still cannot be reached after bootRetries. Only an answer
// from the source signs the listener out.
func accountAtBoot() *music.Account {
	for try := 0; ; try++ {
		p, err := accountOf()
		switch {
		case err == nil && p == nil, errors.Is(err, music.ErrSignIn):
			return nil
		case err == nil:
			return p
		case try+1 >= bootRetries.tries:
			return nil
		}
		time.Sleep(bootRetries.every)
	}
}

// accountOf asks the account's source who is signed in; tests replace it.
var accountOf = func() (*music.Account, error) {
	src, err := sources.Of(accountRef(""))
	if err != nil {
		return nil, err
	}
	ctx, cancel := sourceContext()
	defer cancel()
	return src.Account(ctx)
}

// cookieSignIn signs in with a cookie at the account's source.
func cookieSignIn(text string) (*music.Account, error) {
	m := accountExtensions().Membership
	if m == nil {
		return nil, music.ErrUnsupported
	}
	ctx, cancel := sourceContext()
	defer cancel()
	return m.ImportCookie(ctx, text)
}
