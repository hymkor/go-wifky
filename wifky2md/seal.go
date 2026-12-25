package wifky2md

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	WorkDir  string
	TzFunc   func(time.Time) time.Time
	Redirect map[string]string
	Debug    bool

	Setting map[string]string
	MenuBar string
	NgList  []string

	ReplaceUrl  *strings.Replacer
	CommandOnly bool
}

type Session struct {
	*Config
	Source         string
	Folder         string
	seals          []string
	FootNote       []string
	FootNotePrefix string
	SectionNo      []int
}

func newSession() *Session {
	return &Session{
		Folder: ".",
		Config: &Config{
			WorkDir: ".",
			TzFunc:  (time.Time).Local,
		},
	}
}

func (ses *Session) FilesFolder() string {
	return ses.Folder
}

func (ses *Session) Seal(s string) string {
	s = ses.Unseal(s)
	id := len(ses.seals)
	ses.seals = append(ses.seals, s)
	return fmt.Sprintf("\a{%d}", id)
}

var rxSeal = regexp.MustCompile("\a\\{\\d+\\}")

func (ses *Session) Unseal(src string) string {
	return rxSeal.ReplaceAllStringFunc(src, func(s string) string {
		idStr := s[2 : len(s)-1]
		id, _ := strconv.ParseUint(idStr, 10, 64)
		return ses.seals[id]
	})
}
