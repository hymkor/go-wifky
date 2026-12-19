package wifky2md

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hymkor/go-wifky/internal/utils"
)

type Config struct {
	WorkDir string
	TzFunc  func(time.Time) time.Time
}

type Session struct {
	*Config
	Source   string
	Folder   string
	seals    []string
	FootNote []string
}

func newSession() *Session {
	return &Session{
		Folder: ".",
	}
}

func (ses *Session) Seal(s string) string {
	s = strings.ReplaceAll(s, "\f", utils.ToSafeUrl(ses.Folder))
	s = ses.Unseal(s)
	id := len(ses.seals)
	ses.seals = append(ses.seals, s)
	return fmt.Sprintf("\a(%d)", id)
}

var rxSeal = regexp.MustCompile("\a\\(\\d+\\)")

func (ses *Session) Unseal(src string) string {
	return rxSeal.ReplaceAllStringFunc(src, func(s string) string {
		idStr := s[2 : len(s)-1]
		id, _ := strconv.ParseUint(idStr, 10, 64)
		return ses.seals[id]
	})
}
