package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/recognition"
)

var iconRecognition = strokeIcon(`<path d="M3 10v4m4-8v12m5-15v18m5-15v12m4-8v4"/>`)

type recognitionView struct {
	open    bool
	request context.Context
	cancel  context.CancelFunc

	// status is why nothing was found, note what to know of what was.
	status, note string
	results      []recognition.Result

	// How the listening under way goes: seconds heard and asks missed, as
	// they change, and the level, which the meter reads as it draws.
	heard, missed int
	level         *atomic.Uint32 // float32 bits
	meter         levelMeter
}

// recognizeSong listens and asks what plays; tests replace it.
var recognizeSong = func(ctx context.Context, source recognition.Source, report func(recognition.Progress)) ([]recognition.Result, error) {
	matcher := accountExtensions().Recognize
	if matcher == nil {
		return nil, music.ErrUnsupported
	}
	return recognition.Recognize(ctx, source, matcher.Match, report)
}

// recognitionLimit bounds a recognition: 15 seconds heard, the silence
// before them and the asks.
const recognitionLimit = 45 * time.Second

func (a *app) songRecognitionButton(field ui.Element) {
	panicStub()
}

// openSongRecognition opens the dialog to listen, whatever it last showed:
// Escape closes it from its records too.
func (a *app) openSongRecognition() {
	a.recognized.open, a.recognized.sure = false, false
	a.songRecognition.open = true
}

func (a *app) closeSongRecognition() {
	a.songRecognition.open = false
	a.cancelSongRecognition()
}

func (a *app) cancelSongRecognition() {
	s := &a.songRecognition
	if s.cancel != nil {
		s.cancel()
		s.request, s.cancel = nil, nil
		s.status = ""
	}
}

// recognitionSource is what the listener has songs heard from.
func (a *app) recognitionSource() recognition.Source {
	if a.settings.RecognizeMic {
		return recognition.Microphone
	}
	return recognition.System
}

// setRecognitionSource hears songs from another source, at once.
func (a *app) setRecognitionSource(mic bool) {
	if a.settings.RecognizeMic == mic {
		return
	}
	a.settings.RecognizeMic = mic
	a.settings.save()
	a.cancelSongRecognition()
	a.startSongRecognition()
}

func (a *app) startSongRecognition() {
	s := &a.songRecognition
	if !s.open || s.cancel != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), recognitionLimit)
	s.request, s.cancel = ctx, cancel
	s.status, s.note, s.results = "", "", nil
	s.heard, s.missed = 0, 0
	level := &atomic.Uint32{}
	s.level = level
	source := a.recognitionSource()
	go func() {
		heard, missed := 0, 0
		results, err := recognizeSong(ctx, source, func(p recognition.Progress) {
			level.Store(math.Float32bits(p.Level))
			h, m := int(p.Heard/time.Second), p.Missed
			if h == heard && m == missed {
				return
			}
			heard, missed = h, m
			a.post(func() {
				if s := &a.songRecognition; s.request == ctx {
					s.heard, s.missed = h, m
				}
			})
		})
		// The match is asked without the account, which says nothing of what
		// this listener may play: every VIP song came greyed, and stayed so
		// for a member (1.4.1). Ask again as them.
		tracks := recognizedTracks(ctx, results)
		for i := range results {
			results[i].Track = tracks[i]
		}
		timedOut := ctx.Err() == context.DeadlineExceeded
		a.post(func() {
			if a.songRecognition.request == ctx {
				a.songRecognized(source, results, err, timedOut)
			}
		})
	}()
}

// songRecognized shows what a recognition from source came to.
func (a *app) songRecognized(source recognition.Source, results []recognition.Result, err error, timedOut bool) {
	s := &a.songRecognition
	a.cancelSongRecognition()
	s.results, s.status = results, recognitionStatus(source, len(results), err, timedOut)
	if len(results) > 0 {
		// The likeliest: the others are candidates for the same sound.
		a.rememberRecognized(results[0].Track, time.Now())
	}
	// What was heard may be Cloudy's own.
	t := a.pl.Current()
	if source == recognition.System && t != nil && a.pl.Playing() {
		for _, r := range results {
			if r.Track.Ref() == t.Ref() {
				s.note = "这就是 Cloudy 正在播放的歌。"
			}
		}
	}
}

// recognitionStatus is why a recognition found nothing, none if it did.
func recognitionStatus(source recognition.Source, found int, err error, timedOut bool) string {
	mic := source == recognition.Microphone
	switch {
	case found > 0:
		return ""
	case timedOut:
		return "识别超时，请重试。"
	case errors.Is(err, recognition.ErrNoAudio) && mic:
		return "麦克风没有收到声音，靠近一些再试。"
	case errors.Is(err, recognition.ErrNoAudio):
		return "没听到声音。请在 Windows 默认输出设备上播放音乐，再试一次。"
	case errors.Is(err, recognition.ErrDenied) && mic:
		return "无法使用麦克风。请在 Windows 设置的“隐私和安全性 → 麦克风”里允许桌面应用访问。"
	case errors.Is(err, recognition.ErrNoDevice) && mic:
		return "没有找到麦克风。"
	case errors.Is(err, recognition.ErrNoDevice):
		return "没有找到 Windows 的默认输出设备。"
	case errors.Is(err, recognition.ErrMatch):
		return "暂时无法匹配歌曲，请检查网络后重试。"
	case err != nil && mic:
		return "无法使用麦克风，请检查 Windows 的默认录音设备。"
	case err != nil:
		return "无法采集系统音频，请检查 Windows 的默认输出设备。"
	}
	return "没找到匹配的歌，可以换一段再试。"
}

// recognitionDetailWait bounds how long results wait for their details.
const recognitionDetailWait = 4 * time.Second

// recognizedTracks is the songs of results as the listener has them, with
// their privileges, or as the match gave them where NetEase does not answer
// in time.
func recognizedTracks(ctx context.Context, results []recognition.Result) []music.Track {
	tracks := make([]music.Track, len(results))
	var ids []string
	for i, r := range results {
		tracks[i] = r.Track
		if r.Track.Source == music.NetEase {
			ids = append(ids, r.Track.ID)
		}
	}
	lib := accountExtensions().Library
	if len(ids) == 0 || lib == nil {
		return tracks
	}
	ctx, cancel := context.WithTimeout(ctx, recognitionDetailWait)
	defer cancel()
	got := make(chan []music.Track, 1)
	go func() {
		songs, _ := lib.Details(ctx, ids)
		got <- songs
	}()
	select {
	case songs := <-got:
		music.FromSource(music.NetEase, songs)
		for _, song := range songs {
			for i := range tracks {
				if tracks[i].Ref() == song.Ref() {
					tracks[i] = song
				}
			}
		}
	case <-ctx.Done():
	}
	return tracks
}

// recognizedRow is a song found: its cover and name go to its album, its
// artists to theirs. when is when it was, for a record.
func (a *app) recognizedRow(order int, result recognition.Result, when string, ink paneInk) {
	panicStub()
}

// playRecognized plays a song found, from where it was heard: one that looks
// unplayable is asked about again first, as a greyed song of a list is.
func (a *app) playRecognized(result recognition.Result) {
	play := func(t music.Track) {
		a.closeSongRecognition()
		if at, ok := result.Position(time.Now()); ok {
			a.pl.PlayNowAt(t, at)
		} else {
			a.pl.PlayNow(t)
		}
	}
	if !result.Track.Unavailable {
		play(result.Track)
		return
	}
	a.playGrey([]music.Track{result.Track}, 0, play)
}

// easedHeight builds a part of a dialog that grows and shrinks to what build
// puts in it, rather than jumping.
func (a *app) easedHeight(key string, build func()) {
	panicStub()
}

// recognitionWords is the line under the meter, or over what was found.
func (a *app) recognitionWords() string {
	s := &a.songRecognition
	switch {
	case s.cancel != nil && s.heard == 0:
		return "正在等待声音…"
	case s.cancel != nil && s.missed > 0:
		return fmt.Sprintf("还没认出来，再听一会儿… 已听 %d 秒", s.heard)
	case s.cancel != nil:
		return fmt.Sprintf("正在听… 已听 %d 秒", s.heard)
	case s.status != "":
		return s.status
	case s.note != "":
		return s.note
	case len(s.results) == 0 && a.settings.RecognizeMic:
		return "让麦克风听到要找的歌，再点击开始识曲。"
	case len(s.results) == 0:
		return "先在电脑上播放要找的歌，再点击开始识曲。"
	}
	return ""
}

// meterBars is how many levels the meter shows, and meterStep how often it
// takes one.
const (
	meterBars = 48
	meterStep = 60 * time.Millisecond
)

// levelMeter is the last levels heard, the newest at the end.
type levelMeter struct {
	levels [meterBars]float32
	at     time.Time
}

// step takes level at now, as often as meterStep.
func (m *levelMeter) step(now time.Time, level float32) {
	if now.Sub(m.at) > time.Second {
		*m = levelMeter{at: now}
	}
	for now.Sub(m.at) >= meterStep {
		m.at = m.at.Add(meterStep)
		copy(m.levels[:], m.levels[1:])
		// Loudness is heard by its ratios: quiet music moves the bars too.
		m.levels[meterBars-1] = float32(math.Sqrt(float64(clamp01(level))))
	}
}

// recognitionMeter shows what is being heard moving past, for the listener
// to see that something is. With motion off the words alone say it.
func (a *app) recognitionMeter() {
	panicStub()
}

func (a *app) songRecognitionDialog() {
	panicStub()
}
