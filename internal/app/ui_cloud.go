package app

import (
	"fmt"
	"time"

	"github.com/nya-owo/cloudy/internal/music"
)

// cloudState is the listener's music cloud drive, as the 我的音乐云盘 page
// lists it.
type cloudState struct {
	drive   *music.CloudDrive // its songs at the account's source
	loading bool
	err     string
	gen     int  // the account the drive is loading for (accountGen)
	stale   bool // read again once the reading under way is done
	// deletion asks before songs leave the drive (#75).
	deletion cloudDelete
}

// fetchCloud reads the drive of the account's source; tests replace it.
var fetchCloud = func() (*music.CloudDrive, error) {
	cloud := accountExtensions().Cloud
	if cloud == nil {
		return nil, music.ErrUnsupported
	}
	ctx, cancel := sourceContext()
	defer cancel()
	d, err := cloud.List(ctx)
	if err == nil {
		music.FromSource(accountSource(), d.Tracks)
	}
	return d, err
}

// loadCloud reads the drive once, or again with again.
func (a *app) loadCloud(again bool) {
	s := &a.cloud
	if s.loading && again {
		s.stale = true
	}
	if a.profile == nil || s.loading || (s.drive != nil && !again) {
		return
	}
	s.loading, s.err = true, ""
	gen := a.accountGen
	s.gen = gen
	go func() {
		drive, err := fetchCloud()
		a.post(func() {
			if a.accountGen != gen {
				return
			}
			s.loading = false
			if s.stale {
				s.stale = false
				defer a.loadCloud(true)
			}
			if err != nil {
				s.err = "无法读取音乐云盘，请检查网络后重试"
				return
			}
			s.drive = drive
		})
	}()
}

// cloudUsage says how much of the drive the songs take: how many, how long
// they play, and the room they take of the drive's.
func cloudUsage(d *music.CloudDrive) string {
	var total time.Duration
	for i := range d.Tracks {
		total += d.Tracks[i].Length()
	}
	songs := fmt.Sprintf("%d 首 · %s", len(d.Tracks), longTime(total))
	gb := func(n int64) string {
		if n < 1<<30 {
			return fmt.Sprintf("%d MB", n>>20)
		}
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	}
	if d.Max <= 0 {
		return songs
	}
	return fmt.Sprintf("%s · 已用 %s / %s", songs, gb(d.Used), gb(d.Max))
}

// cloudPage lists the songs the listener uploaded to their cloud drive,
// which play whole whatever their rights: those taken down, or for VIPs.
func (a *app) cloudPage() {
	panicStub()
}

// cloudHeader is the drive's page as a playlist is (listHeader): the cover
// of its newest song, what it holds, and what plays or uploads.
func (a *app) cloudHeader() {
	panicStub()
}
