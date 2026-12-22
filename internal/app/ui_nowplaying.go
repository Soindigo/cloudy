package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/player"
)

var white = style.RGB(255, 255, 255)

// npSettle is how long Now Playing takes to come or go, its spring at rest.
const npSettle = 640 * time.Millisecond

// npTextStart is when the playback controls and lyrics begin to appear.
const npTextStart = 0.45

// npPageBackground fades out what the transparent view still shows through
// before the page is unmounted, and fades it back after it is built again.
func npPageBackground(progress float32) float32 {
	return 1 - easeRange(progress, 0.52, 1)
}

// How Now Playing opens and closes. They end at rest rather than settling as
// a spring does, for what flies to land with nothing left of its speed, and
// closing starts gently, or it would cross the handover in a couple of frames.
var (
	npOpening = ui.Animation{Duration: 580 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}
	npClosing = ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.CubicBezier(0.42, 0, 0.12, 1)}
)

// npShown reports whether Now Playing is open.
func (a *app) npShown() bool { return a.nowPlaying && a.pl.Current() != nil }

// npCovers reports whether Now Playing has come to rest over the whole
// window, the page under it out of sight.
func (a *app) npCovers() bool { return a.npAt() >= 1 }

// npStep has Now Playing open and close as the app says: how far it is, npK,
// is shared by the playback view and the page beneath it, so their handover
// stays in sync even if the animation reverses midway.
func (a *app) npStep() {
	panicStub()
}

// nowPlayingLayer holds Now Playing over the whole window, growing out of
// the player bar as it opens and folding back into it as it closes: the
// bar's shape opens up to the window, showing the view through it, the view
// staying put where it is at full size, so that nothing in it stretches.
func (a *app) nowPlayingLayer() {
	panicStub()
}

// Round the composite in one draw. Clipping the subtree itself makes each
// transformed child share a changing clip mask the size of the reveal.
// The composite has the window's fixed size throughout the transition.
type nowPlayingReveal struct {
	a    *app
	from func() ui.Rect // the player bar, which it grows from
}

func (*nowPlayingReveal) EffectMargin() ui.Point { return ui.Point{} }

func (r *nowPlayingReveal) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	k, from := ui.Untrack(r.a.npAt), r.from()
	scale := p.Scale()
	src := ui.Rect{X: inset.X, Y: inset.Y, W: box.W * scale, H: box.H * scale}
	p.Clip(lerpRect(from, box, k), from.H/2*(1-k), func() { p.ImageRegion(content, src, box, ui.ImageOptions{}) })
}

// nowPlayingView fills the window with what plays: its cover over a slow
// drift of its own colors, the controls, and lyrics that follow the song.
func (a *app) nowPlayingView() {
	panicStub()
}

func (a *app) nowPlayingBody(tr *music.Track, art *artwork, accent style.Color, w, h float32, pointerIn bool, calm float32) {
	panicStub()
}

// Now Playing grows with its window rather than keeping to a column in the
// middle of it: in a wide window the room beside the cover's column, the
// gap after it, the cover and the lyrics' type all grow, so that the
// lyrics, still set from the left, take the width rather than leaving its
// right empty. Past npMaxWidth the two keep together in the middle.

// npMaxWidth is how wide the cover's column and the pane beside it go, at
// most.
const npMaxWidth = 1680

// npSideX is how far in from the sides of a view w wide the cover's column
// and the pane are: a share of the width, at least 72.
func npSideX(w float32) float32 {
	return max(72, w*0.075, (w-npMaxWidth)/2)
}

// npGapX is the room between the cover's column and the pane.
func npGapX(w float32) float32 {
	return max(64, min(136, w*0.055))
}

// npSideMax is how large the cover goes in a view w wide, room allowing.
func npSideMax(w float32) float32 {
	return min(w*0.34, 540)
}

// npLyricGrow is how much larger than at its usual size the lyrics are set
// in a pane paneW wide: none up to 640, at most a quarter more.
func npLyricGrow(paneW float32) float32 {
	return max(1, min(1.25, 1+(paneW-640)/1600))
}

// npLyricEdge is how far from the lyrics pane's top and foot their lines
// fade out.
const npLyricEdge = 72

// npTabsHeight is how tall the row of Now Playing's tabs is, for what is
// under it to start below it.
const npTabsHeight = 28

const (
	npTabsGap = 16 // between the tabs and the cover under them, at least
	npRowFoot = 44 // under the cover's column, for the lyrics' tools
	// npCalmFoot is kept under the column calm: with none, a wide window
	// at its least height grew the cover until the progress touched its
	// foot, half out of sight (the user, 1.3.3-test.1).
	npCalmFoot   = 28
	npRestGuess  = 270 // what goes under the cover, before it is laid out
	npCoverLeast = 96  // the cover's least size, in the shortest window
	npSideLeast  = 280 // how narrow the cover's column goes
	// npStackWidth is the column's width under which the heart, comments
	// and menu go under the title rather than beside it.
	npStackWidth = 380
	// npCardCover is how large the cover must come out over the title;
	// smaller, it goes beside it (the card).
	npCardCover = 150
	npCardSlack = 16 // how much larger it must be to leave the card
	npTitleGap  = 28 // between the cover and the title under it
)

// npPaneBody fills Now Playing's pane with the one chosen, and says which of
// the lyrics' tools it has use for.
func (a *app) npPaneBody(tr *music.Track, h float32) lyricToolSet {
	switch a.npPane {
	case paneLyrics:
		return a.lyricsPane(tr, h)
	case paneComments:
		a.commentsPane(a.commentsFor(tr))
	case paneWiki:
		a.wikiPane(tr)
	case paneProgram:
		a.programPane(tr)
	case paneCaptions:
		a.captionsPane(tr, h)
	default:
		a.queuePane()
	}
	return lyricToolsNone
}

// npInfo is what plays, under or beside the cover: the title, and the
// singers under it.
func (a *app) npInfo(tr *music.Track, titleSize float32) {
	panicStub()
}

// npActions are the heart, the comments, in a room the two listening, and
// 添加到歌单, by what plays.
func (a *app) npActions(tr *music.Track, size float32) {
	// TODO(mygo 1.0): likeCountButton no longer takes a context: give the key to the element it makes with .Key
	a.likeCountButton(just(tr), size, just(white.Alpha(0.7)))
	// TODO(mygo 1.0): commentCountButton no longer takes a context: give the key to the element it makes with .Key
	a.commentCountButton(just(tr), size, just(white.Alpha(0.7)))
	if a.inTogether() {
		// In a room, the two: what opens it (the song menu's row
		// does too).
		// TODO(mygo 1.0): togetherAvatars no longer takes a context: give the key to the element it makes with .Key
		a.togetherAvatars(size, white, style.RGB(40, 36, 46))
	}
	a.npAddButton(tr, size, white.Alpha(0.7))
}

// npControls are the progress, the times by it, play and the volume, under
// what plays; calm, all but the progress fold up. It returns the volume's
// row, which the lyrics' tools go under.
func (a *app) npControls(tr *music.Track, accent style.Color, calm float32) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// npTabsRow is the row of Now Playing's tabs, in the same place for every
// pane, so that they stay put going from one to another: at the top, level
// with the cover's left. They start from the left, so that only the last,
// the comments, moves as its count changes.
func npTabsRow(w float32) ui.Element {
	// TODO(mygo 1.0): .Left(npSideX(w)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Key("tabs").Style(style.Position(style.Absolute), style.Top(topBar()), style.Left(npSideX(w)), style.Height(npTabsHeight), style.Gap(6), style.Align(style.Center))
}

// reveal fades e in while shown holds, as while the pointer is in the
// window, and out when it does not.
func reveal(e ui.Element, shown func() bool) ui.Element {
	return e.Style(ui.LiveOpacity(easedOn(shown, ui.Animation{Duration: 200 * time.Millisecond, NonMotion: true})))
}

// lyricsPaneChosen is the pane of lyrics the listener chose last: what
// the app starts on, before the player is made. Now Playing shows an
// episode's in place of either.
func (a *app) lyricsPaneChosen() int {
	if a.settings.LyricsStage {
		return paneStage
	}
	return paneLyrics
}

// The panes of Now Playing.
const (
	paneLyrics = iota
	paneQueue
	paneStage
	paneComments
	paneProgram
	paneCaptions
	paneWall
	paneWiki
	paneAnalysis
)

// npTab is a tab of Now Playing: its pane, and what it says.
type npTab struct {
	pane  int
	label string
}

// npTabs returns the tabs of Now Playing, in order, for what plays: ⌘1
// chooses the first, ⌘2 the second, and on.
func (a *app) npTabs() []npTab {
	if tr := a.pl.Current(); tr != nil && tr.IsEpisode() {
		tabs := []npTab{{paneProgram, "简介"}}
		if a.captionsShown() {
			tabs = append(tabs, npTab{paneCaptions, "字幕"})
		}
		return append(tabs, npTab{paneQueue, "待播清单"})
	}
	// The comments have no tab: they come out from the right, in their
	// drawer, from the comments button (ui_comment_drawer.go).
	tabs := []npTab{{paneLyrics, "歌词"}, {paneStage, "律动"}, {paneAnalysis, "分析"}, {paneQueue, "待播清单"}, {paneWall, "选歌"}}
	if wikiShown(a.pl.Current()) {
		tabs = append(tabs, npTab{paneWiki, "百科"})
	}
	return tabs
}

// paneTabs fills row with the tabs of Now Playing, a pill sliding under them
// to the one chosen, which it finds laid out in the frame before.
func (a *app) paneTabs(row ui.Element) {
	panicStub()
}

// choosePane shows pane i in Now Playing, remembering lyrics or the stage,
// whichever was chosen, for the next song.
func (a *app) choosePane(i int) {
	a.npPane = i
	if (i == paneLyrics || i == paneStage) && a.settings.LyricsStage != (i == paneStage) {
		a.settings.LyricsStage = i == paneStage
		a.settings.save()
	}
}

// radioChip says which radio plays, over the title: a click on it, or on
// its cross, leaves the radio, playing on the song.
func (a *app) radioChip(name string) {
	panicStub()
}

// qualityTier is the quality a stream plays at, as the badge under the
// progress names it, and the badge's color: "" for one under lossless, or a
// lossless one not yet decoded far enough to tell. NetEase serves a better
// file than its level says: asked for Hi-Res, it answered "lossless" for
// every song of a listener's cache, a third of them 24-bit or 96 kHz, where
// its own lossless goes to 48 kHz/16-bit at most; and a FLAC of the
// listener's own is "lossless" by its name. So the file decides too: past
// 48 kHz or 16 bits, Hi-Res. 超清母带 only NetEase can say (1.4.1-test.11).
func qualityTier(st *player.Stream, rate, bits int) (string, style.Color) {
	if st == nil {
		return "", style.Color{}
	}
	switch {
	case st.Level == "jymaster":
		return "超清母带", style.Hex("#d8b4ff")
	case st.Level == "hires" || bits == 1:
		return "Hi-Res", style.Hex("#ffb86b")
	case !music.Lossless(st.Level) || rate <= 0:
		return "", style.Color{}
	case bits >= 24 || rate > 48000:
		return "Hi-Res", style.Hex("#ffb86b")
	}
	return "无损", style.Hex("#f5d58a")
}

// qualityBadge marks a lossless stream, Hi-Res or 超清母带, as it plays. It
// is as tall as the row of times it sits in: taller, its top was cut off
// as the row folded open again after Now Playing calmed (1.4.1-test.10).
func (a *app) qualityBadge() {
	rate, bits := a.pl.SourceFormat()
	label, ink := qualityTier(a.pl.Stream(), rate, bits)
	if label == "" {
		return
	}
	// TODO(mygo 1.0): .Border(ink.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Key("quality-badge").Style(style.Height(16), style.Padding(0, 6), style.Radius(4), style.Align(style.Center), style.Justify(style.Center), style.BorderWidth(1), style.BorderColor(ink.Alpha(0.55))).
		Label("音质：" + label).Children(func() {
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(9.5), style.FontWeight(800), style.LetterSpacing(0.6), style.TextColor(ink), style.SingleLine(true))
	})
}

// stageBar is the slim bar along the foot of the stage: what plays, where
// it is, and the controls.
func (a *app) stageBar(tr *music.Track, art *artwork, accent style.Color, calm float32) {
	panicStub()
}

func (a *app) paneTab(i int, label string) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// lyricsPane shows the lyrics of tr, and reports which of their tools to
// show with them.
func (a *app) lyricsPane(tr *music.Track, h float32) lyricToolSet {
	panicStub()
	var r0 lyricToolSet
	return r0
}

// linesStyle is how timedLines sets its lines: the size, weight and
// leading of their type; quiet nearly hides them, under a hot comment.
type linesStyle struct {
	size       float32
	weight     int
	lineHeight float32
	focusY     float32 // active line's anchor in the pane, or 0 in the regular view
	blur       bool    // the lines other than the one sung are blurred
	blurLevel  float32 // how much, 0 to 1, 0.5 as designed
	edges      bool    // lines fade as they near the pane's top and foot
	// scrolled is how far the offset moved since the lines were laid out
	// last, which their bounds are of: the frame the glide jumps to the
	// next line, they show that much higher than they were laid out.
	scrolled  float32
	arcY      float32 // arc center in the previous layout's coordinates
	arcInset  float32 // horizontal room reserved for the arc's rightmost point
	arcRadius float32
	tilt      float32 // 1 preserves the original arc, 0 uses the flat layout
	center    bool    // the lines are centered in the pane, not set from the left
	drumR     float32 // the radius of the drum the lines go round, tall, or 0
	bounce    float32 // the strength of the automatic scroll's overshoot
	quiet     bool
	dots      bool          // three dots stand through a long break (#428)
	shift     time.Duration // how early they run, as a line clicked seeks
	// room is how far the pane reaches left of and above where its lines
	// are, for the glow (lyricGlowRoom).
	room float32
}

// inside returns the pane r less the room it keeps for the glow: where
// the lines show, which they fade and are brought to by.
func (st linesStyle) inside(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + st.room, Y: r.Y + st.room, W: r.W - st.room, H: r.H - st.room}
}

// keepGlowRoom makes the lyrics pane scroll, of lines of style st, reach
// as far left and up as the glow round them, its lines kept where they
// were, the foot under them as tall as foot.
func keepGlowRoom(scroll ui.Element, st *linesStyle, foot float32) {
	panicStub()
}

// lyricGlowRoom is how much further than a line's padding the glow round
// it reaches, lines of size set: 3 sigma of its widest blur.
func lyricGlowRoom(size float32) float32 {
	return max(0, float32(math.Ceil(float64(3*lineGlowWide*size)))-10)
}

// lineEdge is how much of a line shows by the lyrics pane's top and foot,
// view: b is where it was laid out last, scrolled how far the offset has
// moved since, and lag how far the glide holds it back. The frame the glide
// jumps to the next line, the offset moves a line on and lag holds the lines
// back as far: they show where they were. Faded by where they were laid out,
// held back by lag alone, they faded as a line lower, and the line gone out
// at the top showed for that frame, a flash at the lyrics' top (#202).
func lineEdge(b, view ui.Rect, scrolled, lag float32) float32 {
	mid := b.Y + b.H/2 - scrolled - lag - view.Y
	return min(easeRange(mid, 0, npLyricEdge), easeRange(view.H-mid, 0, npLyricEdge))
}

// placeLine sets line where the lyrics show it, as laid out last in view
// and held back by lag: faded by the pane's edges, and round the arc or
// the drum.
func (a *app) placeLine(line ui.Element, st linesStyle, view ui.Rect, lag float32) {
	panicStub()
}

// timedLines fills scroll with lines that follow the track playing at
// pos: the line at cur lit, and brought to a third of the way down once
// it changes, but none with cur -1 before the first; a click on one seeks
// to it. The lines are held back by lag, how far the glide to the line
// lit has still to go (lyricGlide). foot, if set, follows the lines.
func (a *app) timedLines(scroll ui.Element, lines []lyrics.Line, pos time.Duration, cur int, lag float32, st linesStyle, foot func()) {
	panicStub()
}

// lyricFocus records the layout inputs that can move the line relative to the arc.
type lyricFocus struct {
	y, width, height, size, tilt float32
	font                         string
	translation, roman           bool
}

// lyricGlide scrolls the lyrics to the line sung with a damped spring.
// ScrollTo moves the offset in every frame,
// and MyGo builds the view again in the frame after each that moved it,
// and its spring creeps over the last pixel for half a second: with a line
// following another every second or two, most of a song. So the offset
// goes to the line at once, in one frame, and the lines are held back by
// what the glide has still to go, its lag, which settles to nothing within
// half a pixel.
type lyricGlide struct {
	on                     bool
	a, b, decay, frequency float64
	start                  time.Time
	// The offset it goes to, set in the next frame (pending), with the lag
	// that holds the lines back from it: the layout of the frame that
	// chose it takes the offset too, the lines built without the lag.
	target  float32
	pending bool
	set     float32 // the offset it set
	// When the listener last scrolled the lines: they stay where they
	// were taken for a while (lyricHold), to pick a line from.
	took  time.Time
	focus lyricFocus
	// The layout changed last frame: an offset moved with it is no
	// scroll of the listener.
	reflowed bool
}

// lyricHold is how long the lines stay where the listener scrolled them
// before following the song again; lyricHoldOver, while the pointer
// stays over them.
const (
	lyricHold     = 4 * time.Second
	lyricHoldOver = 10 * time.Second
)

// holding reports whether the lines stay where the listener scrolled
// them, rather than following the song.
func (g *lyricGlide) holding(scroll ui.Element) bool {
	panicStub()
	var r0 bool
	return r0
}

// lyricOmega is the spring's ω: a line or two away, it comes within half a
// pixel in about 800 ms.
const lyricOmega = 10

// at returns the lag at now, and how fast it changes, in DIPs a second.
func (g *lyricGlide) at(now time.Time) (lag, v float64) {
	if !g.on {
		return 0, 0
	}
	t := now.Sub(g.start).Seconds()
	e := math.Exp(-g.decay * t)
	if g.frequency == 0 {
		lag := g.a + g.b*t
		return lag * e, (g.b - g.decay*lag) * e
	}
	sin, cos := math.Sincos(g.frequency * t)
	lag = g.a*cos + g.b*sin
	return lag * e, (g.frequency*(g.b*cos-g.a*sin) - g.decay*lag) * e
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// to scrolls s to target from the next frame, gliding from where it
// shows, at the speed it went if it was on its way.
func (g *lyricGlide) to(s *ui.ScrollState, target, bounce float32) {
	panicStub()
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// step returns the lag of the lines in this frame, and asks for the next
// while there is one. The listener scrolling stops the glide where it
// shows, and holds the lines there a while.
func (g *lyricGlide) step(s *ui.ScrollState) float32 {
	panicStub()
	var r0 float32
	return r0
}

// queuePane lists the whole queue in play order, the track playing marked
// among the others: a click plays one there, and the list stays as it is.
func (a *app) queuePane() {
	a.queueRows(queueLook{
		text: white, head: white.Alpha(0.5), artist: white.Alpha(0.55), time: white.Alpha(0.4),
		on: white.Alpha(0.12), hover: white.Alpha(0.08), pill: white.Alpha(0.1), dark: a.nowPlaying,
	}, 58, 42)
}

// npLineRest is how large Now Playing's lines are drawn beside the line
// sung, which is at its size.
const npLineRest = 0.8

// npLineMotion is how a line grows as it is sung and shrinks back after: a
// spring with motion full, a short ease without one lite, at once off.
func (a *app) npLineMotion() ui.Animation {
	switch a.motion {
	case motionOff:
		return ui.Animation{}
	case motionLite:
		return ui.Animation{Duration: 220 * time.Millisecond, Ease: motionEase}
	}
	return ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.1}}
}
