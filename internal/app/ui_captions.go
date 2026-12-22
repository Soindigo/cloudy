package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/speech"
)

// captionsPane shows the episode playing's captions as lyrics show, in
// Now Playing: written down on the device as it plays. Without the model,
// it offers to download it.
func (a *app) captionsPane(tr *music.Track, h float32) {
	panicStub()
}

// captionsNote says how the captions are, in the middle of the pane, with
// a button if there is something to do.
func (a *app) captionsNote(text, button string, act func()) {
	panicStub()
}

// modelCard offers to download the model that writes captions, and shows
// how far its download is.
func (a *app) modelCard() {
	m := &a.captions.model
	ui.Column().Style(style.Grow(1), style.Justify(style.Center), style.Gap(14), style.Padding(0, 12, 48, 12), style.MaxWidth(440)).Children(func() {
		ui.Text("为播客生成字幕").Style(style.FontSize(24), style.FontWeight(800), style.LetterSpacing(-0.3))
		ui.Textf("下载语音识别模型（约 %s）后，节目会在本机边播边转写成字幕，像歌词一样随播放滚动，点一句即可跳到那里。音频不会上传。", megabytes(speech.ModelSize())).
			Style(style.FontSize(14), style.LineHeight(1.6), style.TextColor(white.Alpha(0.6)))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if m.downloading {
			share := float32(0)
			if m.total > 0 {
				share = float32(m.done) / float32(m.total)
			}
			ui.Box().Style(style.Height(6), style.Radius(3), style.Background(white.Alpha(0.14)), style.Margin(6, 0, 0, 0)).Children(func() {
				ui.Box().Style(style.Height(6), style.Radius(3), style.Width(style.Percent(share*100)), style.Background(white.Alpha(0.85)))
			})
			ui.Row().Style(style.Align(style.Center)).Children(func() {
				ui.Textf("正在下载 %s / %s", megabytes(m.done), megabytes(m.total)).Style(style.FontSize(12.5), style.FontFeatures("tnum"), style.TextColor(white.Alpha(0.5)))
				ui.Spacer()
				// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
				pillButton(nil, "取消", white.Alpha(0.14), white).OnClick(func() {
					a.cancelModelDownload()
				})
			})
			return
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if m.err != "" {
			ui.Text(m.err).Style(style.FontSize(13), style.TextColor(style.Hex("#ff8a80")))
		}
		label := "下载模型"
		if m.err != "" {
			label = "重试"
		}
		ui.Row().Style(style.Margin(6, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): pillButton no longer takes a context: give the key to the element it makes with .Key
			pillButton(nil, label, white, style.Hex("#141416")).OnClick(func() {
				a.startModelDownload()
			})
		})
	})
}

// megabytes says n bytes in megabytes, or gigabytes once there are many.
func megabytes(n int64) string {
	if n >= 1<<30 {
		return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
	}
	return fmt.Sprintf("%d MB", n>>20)
}

// captionSettings are the settings' rows for captions.
func (a *app) captionSettings(k *settingsKit) {
	row := k.row
	m := &a.captions.model
	s := &a.settings
	row("播客字幕", "播放节目时在本机转写语音，生成可滚动的字幕；转写时会多用一些电量", func() {
		k.toggle("captions", "播客字幕", &s.Captions, !a.modelReady(), a.syncCaptions)
	})
	var desc string
	switch {
	case m.downloading:
		desc = fmt.Sprintf("正在下载 %s / %s", megabytes(m.done), megabytes(m.total))
	case a.modelReady():
		desc = "已下载，占用 " + megabytes(speech.ModelSize())
	default:
		desc = "未下载，约 " + megabytes(speech.ModelSize())
	}
	// What the model is and where its download stands: the row's value.
	k.rowOf(settingRow{label: "语音识别模型", desc: desc, keep: true, tip: "Qwen3-ASR，下载后才能生成字幕"}, func() {
		switch {
		case m.downloading:
			k.button("model", "取消", nil, false, false).OnClick(func() {
				a.cancelModelDownload()
			})
		case a.modelReady():
			k.confirm("model", "删除", false, a.deleteModel)
		default:
			k.button("model", "下载", nil, false, false).OnClick(func() {
				a.startModelDownload()
			})
		}
	})
}
