package wifky

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hymkor/exregexp-go"
)

var seals = map[rune]string{}

type Htm struct {
	text string
}

var enc = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	"\"", "&quot;",
	"'", "&#39;",
	"\r", "",
	"\a", "",
	"\b", "")

func NewHtm(source string) Htm {
	return Htm{
		text: enc.Replace(source),
	}
}

func seal(text string) string {
	ch := rune(0xE000 + len(seals))
	seals[ch] = text
	return string(ch)
}

func (h Htm) replace(r exregexp.Regexp, f func([]string) string) Htm {
	return Htm{
		text: exregexp.ReplaceAllStringSubmatchFunc(r, h.text, f),
	}
}

var rxUnSeal = regexp.MustCompile("[\uE000-\uF8FF]")

func (h Htm) String() string {
	source := h.text
	for {
		result := rxUnSeal.ReplaceAllStringFunc(source, func(s string) string {
			r, _ := utf8.DecodeRuneInString(s)
			if result, ok := seals[r]; ok {
				return result
			} else {
				return s
			}
		})
		if source == result {
			return strings.TrimSpace(result)
		}
		source = result
	}
}

var rxVerbatim = regexp.MustCompile(
	`(?sm)^\s*&lt;pre&gt;(.*?\n)\s*&lt;/pre&gt;|` +
		`^\s*8\&lt;(.*?\n\s*)&gt;8|` +
		"`.`(.*?)`.`")

func (h Htm) callVerbatim() Htm {
	return h.replace(rxVerbatim, func(s []string) string {
		if s[4] != "" {
			return seal(strings.ReplaceAll(s[4], "\n", "<br />"))
		} else if s[1] != "" {
			return seal("<pre>" + s[1] + "</pre>\n")
		} else {
			return seal("<pre>" + s[2] + "</pre>\n")
		}
	})
}

var rxBlockHtml = regexp.MustCompile(`(?s)(?:&lt;blockquote&gt;|6&lt;)(.*?)(?:&lt;/blockquote&gt;|&gt;9)`)

func (h Htm) callBlockHtml() Htm {
	return h.replace(rxBlockHtml, func(s []string) string {
		return seal("<blockquote class=\"block\">" +
			(&Htm{text: s[1]}).callBlockHtml().text +
			"</blockquote>")
	})
}
