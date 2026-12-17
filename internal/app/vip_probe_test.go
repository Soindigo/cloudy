package app

import (
	"context"
	"testing"

	"github.com/nya-owo/cloudy/internal/music"
)

// A VIP song that still looks grey after NetEase is asked again (playGrey)
// is asked for its address: the daily picks' VIP songs play whole for listeners
// without VIP in the official client (#502). One that comes plays; none,
// and the toast says why.
func TestGreyVIPSongAsksForItsStream(t *testing.T) {
	vip := withRights(fixtureTrack(7, music.Track{Name: "会员歌", Duration: 200000}), 1, &fixturePrivilege{ID: 7, Pl: 0})
	asked := make(chan music.Ref, 1)
	streamProbe = func(_ context.Context, song music.Track, _ string) (*music.Stream, error) {
		asked <- song.Ref()
		return nil, music.ErrUnavailable
	}
	defer func(old func(context.Context, music.Track, string) (*music.Stream, error)) { streamProbe = old }(streamProbe)

	a := newTestApp()
	a.profile = &music.Account{ID: "1"}
	a.playIfStreams(playRequest{a.playGen, a.pl.Choice(), a.accountGen}, vip, func(music.Track) {})
	if ref := wait(t, asked, "the stream"); ref != vip.Ref() {
		t.Fatalf("asked for %v", ref)
	}

	if vipToast(&music.Stream{URL: "https://m804.music.126.net/a.flac"}, nil) != "" {
		t.Error("a song with an address did not play")
	}
	if got := vipToast(nil, music.ErrUnavailable); got != "这首歌需要 VIP 才能播放" {
		t.Errorf("toast %q", got)
	}
}
