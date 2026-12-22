package app

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): ui.Element is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// fontPicker is the dialog of the fonts beyond those on offer: every
// family of the system's, and the files the listener imports.
type fontPicker struct {
	open   bool
	query  string
	box    ui.Element
	scroll ui.ScrollState
	names  []string // the system's families, read as the dialog opens
	// lyric says the font chosen is the lyrics' (settings.LyricFont),
	// not the app's.
	lyric bool
	// lang is the language it is chosen for (fontLangs).
	lang int
}

// moreFonts is the last choice of the font select, which opens the picker.
const moreFonts = "更多字体…"

// fontPickerLimit is how many families the list shows at once: each is
// drawn in its own font, which DirectWrite loads the first time.
const fontPickerLimit = 200

func (a *app) openFontPicker(lyric bool, lang int) {
	p := &a.settingsView.fontPick
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	p.open, p.query, p.scroll, p.lyric, p.lang = true, "", ui.ScrollState{}, lyric, lang
	p.names = systemFontNames()
	a.redraw()
}

// setFont makes id the app's font, or the lyrics' when the picker was
// opened for them.
func (a *app) setFont(id string) {
	p := &a.settingsView.fontPick
	*a.fontSetting(p.lyric, p.lang) = id
	a.loadFont()
	a.changed()
	a.redraw()
}

// fontPickerDialog lists the system's fonts, each in itself, to search and
// choose from, and imports a font file.
func (a *app) fontPickerDialog() {
	panicStub()
}

// chooseFontFile asks for a font file; tests replace it.
var chooseFontFile = func(parent *mygo.Window) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: "选择字体文件",
		Filters: []mygo.FileFilter{{Name: "字体", Extensions: []string{"ttf", "otf", "ttc", "otc"}}}})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// importFont copies a font file the listener picks into the app's data,
// where it is registered at every start, and makes it the app's font. The
// dialog waits for the main thread, which shows it.
func (a *app) importFont() {
	win := a.win
	go func() {
		path, err := chooseFontFile(win)
		if err != nil || path == "" {
			return
		}
		file, err := copyFontFile(path)
		a.post(func() {
			if err == nil {
				err = registerImportedFont(file)
			}
			if err != nil {
				log.Printf("import font %s: %v", path, err)
				a.toast = "无法导入这个字体文件"
				a.redraw()
				return
			}
			id := importedFontPrefix + file
			if a.fontsLoaded == nil {
				a.fontsLoaded = map[string]bool{}
			}
			a.fontsLoaded[id] = true
			a.setFont(id)
			a.toast = "已导入并使用「" + fontOf(id).label + "」"
		})
	}()
}

// copyFontFile copies a font into the imported fonts' directory, under its
// own name, and returns that name.
func copyFontFile(path string) (string, error) {
	dir, err := importedFontsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := filepath.Base(path)
	dst := filepath.Join(dir, name)
	if filepath.Clean(path) == filepath.Clean(dst) {
		return name, nil
	}
	in, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return "", err
	}
	return name, out.Close()
}
