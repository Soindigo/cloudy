package app

import (
	s "github.com/egoist/mygo/style"

	"github.com/nya-owo/cloudy/internal/music"
)

type privateAvatarKey struct {
	account int
	userID  string
}

func (a *app) privateAvatar(user music.User, size float32, empty s.Color, visible bool) {
	panicStub()
}
