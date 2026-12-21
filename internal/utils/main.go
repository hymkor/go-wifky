package utils

import (
	"path/filepath"
	"strings"
)

func WithoutExt(fname string) string {
	ext := filepath.Ext(fname)
	return fname[:len(fname)-len(ext)]
}

func ToSafeName(s string) string {
	s = strings.ReplaceAll(s, "[", "&#x005B;")
	s = strings.ReplaceAll(s, "]", "&#x005D;")
	s = strings.ReplaceAll(s, " ", "&#x0020;")
	return s
}

func ToSafeUrl(s string) string {
	s = strings.ReplaceAll(s, "[", "%5B")
	s = strings.ReplaceAll(s, "]", "%5D")
	s = strings.ReplaceAll(s, "(", "%28")
	s = strings.ReplaceAll(s, ")", "%29")
	s = strings.ReplaceAll(s, " ", "%20")
	return s
}

var Sani = strings.NewReplacer(
	"<", "\uFF1C",
	">", "\uFF1E",
	":", "\uFF1A",
	"\"", "\u201D",
	"/", "\uFF0F",
	"\\", "\uFFE5",
	"|", "\uFF5C",
	"?", "\uFF1F",
	"*", "\uFF0A",
	"\x00", "\u2400",
)

func Sanitize(s []string) []string {
	r := make([]string, 0, len(s))
	for _, s1 := range s {
		r = append(r, Sani.Replace(s1))
	}
	return r
}
