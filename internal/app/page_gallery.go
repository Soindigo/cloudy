package app

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The pictures kept for the main window's background (#222): a gallery of
// them, in a pane that grows out of 设置 → 外观 → 自定义背景, each shown as
// the window would look over it, to choose one, add another or delete one.

// pageImageItem is a picture kept for the background: the copy in the
// app's data, and what the listener's file was called.
type pageImageItem struct {
	Path  string `json:"path"`
	Label string `json:"label,omitempty"`
}

// pageGallery is the gallery's state: open, the picture asked to be
// deleted and when (a second click deletes it), and the pictures' small
// copies for its previews, by path.
type pageGallery struct {
	open     bool
	shutAt   time.Time // when a press outside it closed it
	deleting string
	deleteAt time.Time
	leave    *pageLeave // the picture on its way out, or back in
	undo     *pageUndo  // the picture last deleted, which may be put back
	cellH    float32    // how far down a row of cards the next one is
	cols     int        // how many cards a row has
	// gpuAt is when the gallery last painted on the GPU, which a card
	// burns on: on the CPU it fades, as in Lite. A paint off screen, on the
	// CPU, as a capture of the window hidden, leaves it.
	gpuAt     time.Time
	thumbs    map[string]*pageThumb
	thumbBusy map[string]bool
	thumbSeen map[string]time.Time // when each preview was last asked for (trimPageThumbs)
}

// pageThumb is a picture of the gallery small, as it is and blurred.
type pageThumb struct {
	sharp, soft *ui.Bitmap
	w, h        float32
	failed      bool
}

// pageThumbLong is how many pixels across a picture's preview keeps.
const pageThumbLong = 480

// pageShutFor is how soon after a press outside closed the gallery a
// click on what opens it is the end of that press, not one to open it.
const pageShutFor = 500 * time.Millisecond

// pageDeleteFor is how long the second click that deletes a picture may
// come after the first.
const pageDeleteFor = 3 * time.Second

// pageImages are the pictures kept, the one chosen among them: one chosen
// before there was a gallery is kept in it.
func (a *app) pageImages() []pageImageItem {
	s := &a.settings
	if s.PageImage != "" && !slices.ContainsFunc(s.PageImages, func(it pageImageItem) bool { return it.Path == s.PageImage }) {
		s.PageImages = append(s.PageImages, pageImageItem{Path: s.PageImage, Label: s.PageImageLabel})
	}
	return s.PageImages
}

// pageThumbOf is the preview of the picture at path, loaded off the main
// thread the first time it is asked for: nil until it is.
func (a *app) pageThumbOf(path string) *pageThumb {
	g := &a.pageGallery
	if t := g.thumbs[path]; t != nil {
		g.thumbSeen[path] = time.Now()
		return t
	}
	if g.thumbBusy[path] || a.win == nil {
		return nil
	}
	if g.thumbBusy == nil {
		g.thumbBusy, g.thumbs, g.thumbSeen = map[string]bool{}, map[string]*pageThumb{}, map[string]time.Time{}
	}
	g.thumbBusy[path] = true
	go func() {
		t := readPageThumb(path)
		a.post(func() {
			delete(g.thumbBusy, path)
			g.thumbs[path], g.thumbSeen[path] = t, time.Now()
		})
	}()
	return nil
}

// readPageThumb reads the picture at path small, as it is and blurred.
func readPageThumb(path string) *pageThumb {
	b, err := os.ReadFile(path)
	if err != nil {
		return &pageThumb{failed: true}
	}
	img, err := decodeImage(b)
	if err != nil {
		return &pageThumb{failed: true}
	}
	small := fitImage(img, pageThumbLong)
	r := small.Bounds()
	return &pageThumb{sharp: ui.NewBitmap(small), soft: ui.NewBitmap(blurPageImage(small)), w: float32(r.Dx()), h: float32(r.Dy())}
}

// pickPageImage asks for pictures for the main window's background, keeps
// a copy of each in the app's data and the gallery, and chooses the first.
func (a *app) pickPageImage() {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "添加背景图片", Multiple: true,
			Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "webp", "bmp", "gif"}}}})
		if err != nil || len(paths) == 0 {
			return
		}
		var kept []pageImageItem
		failed := false
		for _, p := range paths {
			to, err := keepPageImage(p)
			if err != nil {
				failed = true
				continue
			}
			kept = append(kept, pageImageItem{Path: to, Label: filepath.Base(p)})
		}
		a.post(func() { a.addPageImages(kept, failed) })
	}()
}

// addPageImages keeps pictures in the gallery, and chooses the first.
func (a *app) addPageImages(kept []pageImageItem, failed bool) {
	if failed {
		a.toast = "有图片读取失败，请换一张"
	}
	if len(kept) == 0 {
		return
	}
	a.pageImages()
	a.settings.PageImages = append(a.settings.PageImages, kept...)
	a.choosePageImage(kept[0].Path)
}

// choosePageImage makes the kept picture at path the background, or none
// if "".
func (a *app) choosePageImage(path string) {
	s := &a.settings
	// The picture there was fades out as none is chosen.
	a.pageImgOut = pageImageState{}
	if path == "" && s.PageImage != "" && a.pageImg.bmp != nil && a.pageImg.path == s.PageImage {
		a.pageImgOut = a.pageImg
	}
	s.PageImage, s.PageImageLabel = path, ""
	for _, it := range a.pageImages() {
		if it.Path == path {
			s.PageImageLabel = it.Label
		}
	}
	a.pageImg = pageImageState{}
	a.loadPageImage()
	a.changed()
}

// setPageImage makes path the background picture, or none if "".
func (a *app) setPageImage(path string) { a.choosePageImage(path) }

// deletePageImage takes the picture at path out of the gallery and deletes
// its copy; the background it was is none then.
func (a *app) deletePageImage(path string) {
	s := &a.settings
	list := a.pageImages()
	s.PageImages = slices.DeleteFunc(slices.Clone(list), func(it pageImageItem) bool { return it.Path == path })
	if s.PageImage == path {
		a.choosePageImage("")
	} else {
		a.changed()
	}
	if isKeptPageImage(path) {
		os.Remove(path) // at once: 撤销删除 may write it back
	}
}

// isKeptPageImage says path is a copy the app keeps, which it may delete,
// not a picture of the listener's own.
func isKeptPageImage(path string) bool {
	return strings.HasPrefix(filepath.Base(path), pageImageName+"-")
}

// keepPageImage copies the picture at from into the app's data, under a
// name of its own.
func keepPageImage(from string) (string, error) {
	b, err := os.ReadFile(from)
	if err != nil {
		return "", err
	}
	if _, err := decodeImage(b); err != nil {
		return "", err
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(from))
	to := filepath.Join(dir, pageImageName+"-"+strconv.FormatInt(time.Now().UnixNano(), 36)+ext)
	if err := os.WriteFile(to, b, 0o644); err != nil {
		return "", err
	}
	return to, nil
}

// pageImageRows are the background's settings: 自定义背景, which opens the
// gallery, saying the picture chosen; chosen, how much of it shows, and
// whether it is soft.
func (a *app) pageImageRows(k *settingsKit) {
	panicStub()
}

// pageGalleryW is how wide the gallery is, and pageCardW one of its cards.
const (
	pageGalleryW = 600
	pageCardW    = 172
	pageCardH    = pageCardW * 10 / 16
)

// pageGalleryPane is the gallery, grown out of the row that opens it, from:
// 不使用, then the pictures kept, each as the window would look over it,
// the one chosen ringed, then 添加图片.
func (a *app) pageGalleryPane(from ui.Rect) {
	panicStub()
}

// pageCard is a card of the gallery: it, as the window would look over it
// (none for 不使用), its name under it, ringed if chosen; under the pointer
// it rises a little and offers to delete it, which a second click does.
// shift says how far it stands from its place, as the cards about one on
// its way slide (pageSlotShift); it returns the card's column.
func (a *app) pageCard(it pageImageItem, ink paneInk, shift func() (float32, float32, int)) ui.Element {
	panicStub()
	var r0 ui.Element
	return r0
}

// pageDeleteButton deletes the picture it of the gallery: once clicked it
// says 删除 in red, and a second click in pageDeleteFor deletes it.
func (a *app) pageDeleteButton(it pageImageItem) {
	panicStub()
}

// pageAddCard adds pictures to the gallery.
func (a *app) pageAddCard(ink paneInk, shift func() (float32, float32, int)) {
	panicStub()
}

// drawPagePreview draws, in r, the window as it would look over the picture
// of thumb (none, plain), shown show of the way, soft or sharp: its
// sidebar, a page of cards, the bar floating at its foot.
func drawPagePreview(p *ui.Painter, r ui.Rect, thumb *pageThumb, show float32, soft, dark bool, bg, text style.Color) {
	p.Fill(r, bg, 0)
	if thumb != nil && !thumb.failed {
		bmp := thumb.sharp
		if soft {
			bmp = thumb.soft
		}
		p.ImageRegion(bmp, ui.Rect{}, coverRect(r, thumb.w, thumb.h), ui.ImageOptions{Tint: white.Alpha(show)})
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H / 3}, ui.LinearGradient{Angle: 180, From: bg.Alpha(0.35), To: bg.Alpha(0)}, 0)
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H*2/3, W: r.W, H: r.H / 3}, ui.LinearGradient{Angle: 180, From: bg.Alpha(0), To: bg.Alpha(0.4)}, 0)
	}
	// The sidebar, under a heavier veil, and its rows.
	sw := r.W * 0.27
	if thumb != nil && !thumb.failed {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: sw, H: r.H}, bg.Alpha(0.34), 0)
	} else {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: sw, H: r.H}, text.Alpha(0.04), 0)
	}
	ink := text.Alpha(0.28)
	if dark {
		ink = text.Alpha(0.34)
	}
	for i := range 5 {
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 12 + float32(i)*11, W: sw - 18 - float32(i%3)*6, H: 4}, ink, 2)
	}
	// A page: its title, and a row of cards.
	px := r.X + sw + 10
	p.Fill(ui.Rect{X: px, Y: r.Y + 12, W: r.W * 0.28, H: 7}, text.Alpha(0.5), 3.5)
	cw := (r.X + r.W - 10 - px - 12) / 3
	for i := range 3 {
		p.Fill(ui.Rect{X: px + float32(i)*(cw+6), Y: r.Y + 28, W: cw, H: cw}, text.Alpha(0.1), 5)
	}
	// The bar, floating.
	bar := ui.Rect{X: px - 4, Y: r.Y + r.H - 20, W: r.X + r.W - 6 - (px - 4), H: 12}
	p.Fill(bar, bg.Alpha(0.82), 6)
	p.Border(bar, text.Alpha(0.08), 0.5, 6)
}

// maxPageThumbs is how many previews the gallery keeps once closed, those
// asked for last: each is about a megabyte, as it is and blurred.
const maxPageThumbs = 64

// trimPageThumbs bounds the previews kept while the gallery is closed.
// Open, it asks for all of its pictures each time it builds, and a bound
// below them would read them again and again.
func (a *app) trimPageThumbs() {
	g := &a.pageGallery
	if g.open {
		return
	}
	trimMap(g.thumbs, maxPageThumbs, func(path string) time.Time { return g.thumbSeen[path] }, func(string, *pageThumb) bool { return false })
	for path := range g.thumbSeen {
		if g.thumbs[path] == nil {
			delete(g.thumbSeen, path)
		}
	}
}
