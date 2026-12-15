package wifky2md

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hymkor/exregexp-go"
)

type convPair struct {
	Pattern *regexp.Regexp
	Replace func([]string) (string, bool)
}

func (c *convPair) Conv(input string, seal func(string) string) string {
	return exregexp.ReplaceAllStringSubmatchFunc(
		c.Pattern,
		input,
		func(m []string) string {
			if r, ok := c.Replace(m); ok {
				return seal(r)
			}
			return m[0]
		})
}

func chomp(s string) string {
	if len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '\r' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[0] == '\r' {
		s = s[1:]
	}
	if len(s) > 0 && s[0] == '\n' {
		s = s[1:]
	}
	return s
}

func toSafeName(s string) string {
	s = strings.ReplaceAll(s, "[", "&#x005B;")
	s = strings.ReplaceAll(s, "]", "&#x005D;")
	s = strings.ReplaceAll(s, " ", "&#x0020;")
	return s
}

var sani = strings.NewReplacer(
	"<", "\uFF1C",
	">", "\uFF1E",
	":", "\uFF1A",
	"\"", "\u201D",
	"/", "\uFF0F",
	"\\", "\uFFE5",
	"|", "\uFF5C",
	"?", "\uFF1F",
	"*", "\uFF0A",
)

func pageToUrl(s string) string {
	return sani.Replace(s) + ".md"
}

func toSafeUrl(s string) string {
	s = strings.ReplaceAll(s, "[", "%5B")
	s = strings.ReplaceAll(s, "]", "%5D")
	s = strings.ReplaceAll(s, " ", "%20")
	return s
}

func isNgUrl(url string) bool {
	return strings.Contains(url, "sourceforge.jp") ||
		strings.Contains(url, "hpcgi2.nifty.com") ||
		strings.Contains(url, "osdn.net") ||
		strings.Contains(url, "osdn.jp")
}

func makeLink(text, url string) string {
	if isNgUrl(url) {
		if text == url {
			return fmt.Sprintf("~~%c<!-- -->%s~~", url[0], url[1:])
		}
		return fmt.Sprintf("~~%s(%c<!-- -->%s)~~", text, url[0], url[1:])
	}
	var buffer strings.Builder

	ext := strings.ToLower(path.Ext(url))
	switch ext {
	case ".jpg", ".png", ".gif":
		buffer.WriteByte('!')
	}
	fmt.Fprintf(&buffer, "[%s](", toSafeName(text))
	if !strings.HasPrefix(url, "http") && ext != ".md" {
		buffer.WriteString("\f/")
	}
	fmt.Fprintf(&buffer, "%s)", toSafeUrl(url))
	return buffer.String()
}

var convTables = []convPair{
	{ // 8< >8
		Pattern: regexp.MustCompile(`(?s)8<(.*?)>8`),
		Replace: func(m []string) (string, bool) {
			return fmt.Sprintf("```\n%s\n```\n", chomp(m[1])), true
		},
	},
	{
		Pattern: regexp.MustCompile(`(?m)^//.*$`),
		Replace: func(m []string) (string, bool) {
			return "", true
		},
	},
	{ // [text|http://example.com//]
		Pattern: regexp.MustCompile(`\[(.*?)\|(http.*?)\]`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], m[2]), true
		},
	},
	{ // [text|./]
		Pattern: regexp.MustCompile(`\[(.*?)\|(\..*?)\]`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], m[2]), true
		},
	},
	{ // http://example.com/to{text}
		Pattern: regexp.MustCompile(`(https?://[^\{\n]*?)\{([^\}]*)\}`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[2], m[1]), true
		},
	},
	{ // http://example.com
		Pattern: regexp.MustCompile(`https?\:\/\/\S*`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[0], m[0]), true
		},
	},
	{ // [[text|PageName]]
		Pattern: regexp.MustCompile(`\[\[(.*?)\|(.*?)\]\]`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], pageToUrl(m[2])), true
		},
	},
	{ // [[PageName]]
		Pattern: regexp.MustCompile(`\[\[(.*?)\]\]`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], pageToUrl(m[1])), true
		},
	},
	{ // >>{PageName}{text}
		Pattern: regexp.MustCompile(`>>\{(.*?)\}\{(.*?)\}`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[2], pageToUrl(m[1])), true
		},
	},
	{ // >>{Page}
		Pattern: regexp.MustCompile(`>>\{(.*?)\}`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], pageToUrl(m[1])), true
		},
	},
	{ // <<{filename}{text}
		Pattern: regexp.MustCompile(`<<\{(.*?)\}\{(.*?)\}`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[2], m[1]), true
		},
	},
	{ // <<{filename}
		Pattern: regexp.MustCompile(`<<\{(.*?)\}`),
		Replace: func(m []string) (string, bool) {
			return makeLink(m[1], m[1]), true
		},
	},
	{ // ''''big''''
		Pattern: regexp.MustCompile(`''''(.*?)''''`),
		Replace: func(m []string) (string, bool) {
			return "**" + m[1] + "**", true
		},
	},
	{ // '''bold'''
		Pattern: regexp.MustCompile(`'''(.*?)'''`),
		Replace: func(m []string) (string, bool) {
			return "**" + m[1] + "**", true
		},
	},
	{ // ''italic''
		Pattern: regexp.MustCompile(`''(.*?)''`),
		Replace: func(m []string) (string, bool) {
			return "*" + m[1] + "*", true
		},
	},
	{ // ==strike=={   }
		Pattern: regexp.MustCompile(`==(.*?)=={(.*?)}`),
		Replace: func(m []string) (string, bool) {
			return "~~" + m[1] + "~~ **" + m[2] + "**", true
		},
	},
	{ // ==strike==
		Pattern: regexp.MustCompile(`==(.*?)==`),
		Replace: func(m []string) (string, bool) {
			return "~~" + m[1] + "~~", true
		},
	},
	{ // ** list
		Pattern: regexp.MustCompile(`(?m)^(\*+)\s*`),
		Replace: func(m []string) (string, bool) {
			level := len(m[1])
			var buffer strings.Builder
			for i := 1; i < level; i++ {
				buffer.WriteString("  ")
			}
			buffer.WriteString("* ")
			return buffer.String(), true
		},
	},
	{ // ++ numbered list
		Pattern: regexp.MustCompile(`(?m)^(\++)(\s*)`),
		Replace: func(m []string) (string, bool) {
			level := len(m[1])
			var buffer strings.Builder
			for i := 1; i < level; i++ {
				buffer.WriteString("  ")
			}
			buffer.WriteString("1. ")
			buffer.WriteString(m[2])
			return buffer.String(), true
		},
	},
	{ // ## section
		Pattern: regexp.MustCompile(`(?m)^(\!+)\s*`),
		Replace: func(m []string) (string, bool) {
			switch len(m[1]) {
			case 4: // <h1>
				return "# ", true
			case 3: // <h3>
				return "### ", true
			case 2: // <h4>
				return "#### ", true
			case 1: // <H5>
				return "##### ", true
			default:
				return "", false
			}
		},
	},
	{ // :: item description
		Pattern: regexp.MustCompile(`(?m)^\s*::\s*`),
		Replace: func(m []string) (string, bool) {
			return "  * ", true
		},
	},
	{ // :: item description
		Pattern: regexp.MustCompile(`(?m)^\s*:\s*`),
		Replace: func(m []string) (string, bool) {
			return "* ", true
		},
	},
	{ // <<<< ... >>>> <h5>
		Pattern: regexp.MustCompile(`(?m)^<<<<.*?>>>>`),
		Replace: func(m []string) (string, bool) {
			return "#### " + m[0][4:len(m[0])-4], true
		},
	},
	{ // <<< ... >>> <h4>
		Pattern: regexp.MustCompile(`(?m)^<<<.*?>>>`),
		Replace: func(m []string) (string, bool) {
			return "### " + m[0][3:len(m[0])-3], true
		},
	},
	{ // << ... >> <h3>
		Pattern: regexp.MustCompile(`(?m)^<<.*?>>`),
		Replace: func(m []string) (string, bool) {
			return "### " + m[0][2:len(m[0])-2], true
		},
	},
	{ // ||
		Pattern: regexp.MustCompile("(?s)\n\n(\\|\\|.*?)\n\n"),
		Replace: func(m []string) (string, bool) {
			table := [][]string{}
			ncolumns := 0
			for _, line := range strings.Split(m[1], "||") {
				for len(line) > 0 && line[0] == '|' {
					line = line[1:]
				}
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				cols := strings.Split(line, "|")
				if len(cols) > 0 {
					table = append(table, cols)
				}
				if len(cols) > ncolumns {
					ncolumns = len(cols)
				}
			}
			var buf strings.Builder
			if len(table) <= 0 {
				return "", false
			}
			fmt.Fprintln(&buf)
			for _, c := range table[0] {
				fmt.Fprintf(&buf, "| %s ", strings.ReplaceAll(c, "\n", " "))
			}
			fmt.Fprintln(&buf)
			for i := 0; i < ncolumns; i++ {
				buf.WriteString("|--")
			}
			fmt.Fprintln(&buf)
			for _, line := range table[1:] {
				for _, c := range line {
					fmt.Fprintf(&buf, "| %s ", strings.ReplaceAll(c, "\n", " "))
				}
				fmt.Fprintln(&buf)
			}
			fmt.Fprintln(&buf)
			return buf.String(), true
		},
	},
	{ // ""
		Pattern: regexp.MustCompile("(?s)\n\"\"(.*?)\n\n"),
		Replace: func(m []string) (string, bool) {
			return fmt.Sprintf("\n> %s\n", chomp(m[1])), true
		},
	},
	{ // 6< >9
		Pattern: regexp.MustCompile(`(?s)6<(.*?)>9`),
		Replace: func(m []string) (string, bool) {
			return fmt.Sprintf("\n> %s\n", chomp(m[1])), true
		},
	},
}

var (
	rxVerb    = regexp.MustCompile("`.`")
	rxCommand = regexp.MustCompile(`\(\(.*?\)\)`)
)

func (ses *Session) verb(text string) string {
	for {
		start := rxVerb.FindStringIndex(text)
		if len(start) <= 0 {
			return text
		}
		marker := text[start[0]:start[1]]
		end := strings.Index(text[start[1]:], marker)
		if end < 0 {
			return text
		}
		var buffer strings.Builder
		buffer.WriteString(text[:start[0]])
		body := text[start[1]:][:end]
		buffer.WriteString(ses.Seal("`` " + body + " ``"))
		buffer.WriteString(text[start[1]:][end+len(marker):])
		text = buffer.String()
	}
}

func (ses *Session) cmdRecentDays(countStr string) string {
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return err.Error()
	}
	entries, err := os.ReadDir(ses.WorkDir)
	if err != nil {
		return err.Error()
	}
	sort.Slice(entries, func(i, j int) bool {
		var t1, t2 time.Time
		f1, err := entries[i].Info()
		if err == nil {
			t1 = f1.ModTime()
		}
		f2, err := entries[j].Info()
		if err == nil {
			t2 = f2.ModTime()
		}
		return t1.After(t2)
	})
	var buffer strings.Builder
	buffer.WriteByte('\n')
	date := ""
	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if !strings.EqualFold(ext, ".txt") {
			continue
		}
		if f, err := entry.Info(); err == nil {
			newDate := f.ModTime().UTC().Format("2006/01/02")
			if date != newDate {
				if count--; count < 0 {
					break
				}
				date = newDate
				fmt.Fprintf(&buffer, "- %s\n", date)
			}
		}
		page := name[:len(name)-len(ext)]
		fmt.Fprintf(&buffer, "  - [%s](%s.md)\n", toSafeName(page), toSafeUrl(page))
	}
	buffer.WriteByte('\n')
	return buffer.String()
}

func (ses *Session) cmdRecentDiary(countStr string) string {
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return err.Error()
	}
	entries, err := os.ReadDir(ses.WorkDir)
	if err != nil {
		return err.Error()
	}
	sort.Slice(entries, func(i, j int) bool {
		var t1, t2 time.Time
		f1, err := entries[i].Info()
		if err == nil {
			t1 = f1.ModTime()
		}
		f2, err := entries[j].Info()
		if err == nil {
			t2 = f2.ModTime()
		}
		return t1.After(t2)
	})
	var buffer strings.Builder
	buffer.WriteByte('\n')
	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if !strings.EqualFold(ext, ".txt") || name[0] != '(' {
			continue
		}
		if count--; count < 0 {
			break
		}
		page := name[:len(name)-len(ext)]
		fmt.Fprintf(&buffer, "- [%s](%s.md)\n", toSafeName(page), toSafeUrl(page))
	}
	buffer.WriteByte('\n')
	return buffer.String()
}

func (ses *Session) cmdComment() string {
	fd, err := os.Open(filepath.Join(WithoutExt(ses.Source)+".files", "comment.0"))
	if err != nil {
		return fmt.Sprintf("%s: %v", ses.Folder, err.Error())
	}
	defer fd.Close()

	sc := bufio.NewScanner(fd)
	var buffer strings.Builder
	for sc.Scan() {
		line := sc.Text()
		field := strings.Split(line, "\t")
		if len(field) >= 3 {
			fmt.Fprintf(&buffer, "**%s** %s (%s)\n\n",
				field[1],
				strings.ReplaceAll(field[2], "^r^n", "  \n"),
				field[0])
		} else {
			fmt.Fprintf(&buffer, "<-- %#v -->", line)
		}
	}
	return buffer.String()
}

func (ses *Session) convInline(text string) string {
	text = ses.verb(text)
	for _, c := range convTables {
		text = c.Conv(text, ses.Seal)
	}
	fn := []string{}
	text = rxCommand.ReplaceAllStringFunc(text, func(s string) string {
		cmdline := s[2 : len(s)-2]
		field := strings.Fields(cmdline)
		if len(field) >= 1 {
			arg := strings.TrimSpace(cmdline[len(field[0]):])
			switch field[0] {
			case "fn":
				s = fmt.Sprintf("[^fn%d]", len(fn))
				fn = append(fn, arg)
			case "comment":
				s = ses.cmdComment()
			case "recentdays":
				s = ses.cmdRecentDays(arg)
			case "recentdiary":
				s = ses.cmdRecentDiary(arg)
			default:
				s = fmt.Sprintf("<!-- %s -->", s)
			}
		}
		return s
	})
	if len(fn) > 0 {
		var buffer strings.Builder
		buffer.WriteString(text)
		buffer.Write([]byte{'\n', '\n'})
		for i, note := range fn {
			fmt.Fprintf(&buffer, "[^fn%d]: %s\n", i, note)
		}
		text = buffer.String()
	}
	return text
}

func WithoutExt(fname string) string {
	ext := filepath.Ext(fname)
	return fname[:len(fname)-len(ext)]
}

func preprocess(s string) string {
	const bom = "\uFEFF"
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, bom) {
		return s[len(bom):]
	}
	return s
}

func ConvFile(fname string, workDir string, out io.Writer) error {
	fd, err := os.Open(fname)
	if err != nil {
		return fmt.Errorf("%s: %w", fname, err)
	}
	defer fd.Close()

	var stamp string
	if stat, err := fd.Stat(); err == nil {
		stamp = stat.ModTime().Format("2006-01-02 15:04:05")
	}

	sourceBin, err := io.ReadAll(fd)
	if err != nil {
		return err
	}

	title := WithoutExt(filepath.Base(fname))
	session := &Session{
		WorkDir: workDir,
		Source:  fname,
		Folder:  title + ".files",
	}
	source := preprocess(string(sourceBin))
	source = session.convInline(source)
	for {
		result := session.Unseal(source)
		if result == source {
			if stamp != "" {
				fmt.Fprintf(out, "<!-- timestamp: %s -->\n", stamp)
			}
			_, err = io.WriteString(out, result)
			return err
		}
		source = result
	}
}
