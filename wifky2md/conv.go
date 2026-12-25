package wifky2md

import (
	"bufio"
	"crypto/sha256"
	"encoding/base32"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hymkor/exregexp-go"

	"github.com/hymkor/go-wifky/internal/utils"
)

type convTool = *Session

type convPair struct {
	Pattern *regexp.Regexp
	Replace func([]string, convTool) string
}

func (c *convPair) Conv(input string, info convTool) string {
	return exregexp.ReplaceAllStringSubmatchFunc(
		c.Pattern,
		input,
		func(m []string) string {
			return c.Replace(m, info)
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

func (ses *Session) PageToUrl(s string) string {
	if ses.Redirect != nil {
		if where, ok := ses.Redirect[s]; ok {
			s = where
		}
	}
	return utils.Sani.Replace(s) + ".md"
}

func (ses *Session) IsNgList(url string) bool {
	for _, word := range ses.NgList {
		if strings.Contains(url, word) {
			return true
		}
	}
	return false
}

func makeNgLink(text, url string, tool convTool) string {
	const phrase = "Link removed for security reasons: "

	unlinkedUrl := fmt.Sprintf("~~%c<!-- -->%s~~", url[0], url[1:])
	if text == url {
		return tool.Seal(unlinkedUrl)
	}
	marker := tool.MakeFootNote(phrase + unlinkedUrl)
	return tool.Seal(fmt.Sprintf("~~%s~~%s", strings.TrimSpace(text), marker))
}

func makeLink(text, url string, tool convTool) string {

	if tool.IsNgList(url) {
		return makeNgLink(text, url, tool)
	}
	if strings.HasPrefix(url, "http") {
		if tool.ReplaceUrl != nil {
			url = tool.ReplaceUrl.Replace(url)
		}
		if text == url {
			return tool.Seal(url)
		}
	}
	var buffer strings.Builder

	ext := strings.ToLower(path.Ext(url))
	switch ext {
	case ".jpg", ".png", ".gif":
		buffer.WriteByte('!')
	}
	fmt.Fprintf(&buffer, "[%s](", utils.ToSafeName(text))
	if !strings.HasPrefix(url, "http") && ext != ".md" {
		buffer.WriteString(utils.ToSafeUrl(tool.FilesFolder()))
		buffer.WriteByte('/')
	}
	fmt.Fprintf(&buffer, "%s)", utils.ToSafeUrl(url))
	return tool.Seal(buffer.String())
}

func blockQuote(m []string, tool convTool) string {
	marker := tool.Seal("> ")
	s := strings.TrimRight(m[1], "\r\n")
	s = strings.TrimLeft(s, "\r\n")
	s = strings.ReplaceAll(s, "\n   ", "\n \u3000")
	if after, found := strings.CutPrefix(s, "   "); found {
		s = " \u3000" + after
	}
	s = strings.ReplaceAll(s, "\n", "\n"+marker)
	return marker + s
}

var convTables = []convPair{
	{
		Pattern: regexp.MustCompile(`(?m)^//.*$`),
		Replace: func(m []string, _ convTool) string {
			return ""
		},
	},
	{ // [text|http://example.com//]
		Pattern: regexp.MustCompile(`\[(.*?)\|(http.*?)\]`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], m[2], tool)
		},
	},
	{ // [text|./]
		Pattern: regexp.MustCompile(`\[(.*?)\|(\..*?)\]`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], m[2], tool)
		},
	},
	{ // ==http://example.com/to{text}==
		Pattern: regexp.MustCompile(`==(https?://[^\{\n]*?)\{([^\}]*)\}==`),
		Replace: func(m []string, tool convTool) string {
			return makeNgLink(m[2], m[1], tool)
		},
	},
	{ // http://example.com/to{text}
		Pattern: regexp.MustCompile(`(https?://[^\{\n]*?)\{([^\}]*)\}`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[2], m[1], tool)
		},
	},
	{ // ==http://example.com==
		Pattern: regexp.MustCompile(`==(https?\:\/\/[^=]*?)==`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], m[1], tool)
		},
	},
	{ // http://example.com
		Pattern: regexp.MustCompile(`https?\:\/\/\S*`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[0], m[0], tool)
		},
	},
	{ // [[text|PageName]]
		Pattern: regexp.MustCompile(`\[\[(.*?)\|(.*?)\]\]`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], tool.PageToUrl(m[2]), tool)
		},
	},
	{ // [[PageName]]
		Pattern: regexp.MustCompile(`\[\[(.*?)\]\]`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], tool.PageToUrl(m[1]), tool)
		},
	},
	{ // >>{PageName}{text}
		Pattern: regexp.MustCompile(`>>\{(.*?)\}\{(.*?)\}`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[2], tool.PageToUrl(m[1]), tool)
		},
	},
	{ // >>{Page}
		Pattern: regexp.MustCompile(`>>\{(.*?)\}`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], tool.PageToUrl(m[1]), tool)
		},
	},
	{ // <<{filename}{text}
		Pattern: regexp.MustCompile(`<<\{(.*?)\}\{(.*?)\}`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[2], m[1], tool)
		},
	},
	{ // <<{filename}
		Pattern: regexp.MustCompile(`<<\{(.*?)\}`),
		Replace: func(m []string, tool convTool) string {
			return makeLink(m[1], m[1], tool)
		},
	},
	{ // ''''big''''
		Pattern: regexp.MustCompile(`''''(.*?)''''`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("<big>") + m[1] + tool.Seal("</big>")
		},
	},
	{ // '''bold'''
		Pattern: regexp.MustCompile(`'''(.*?)'''`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("**") + m[1] + tool.Seal("**")
		},
	},
	{ // ''italic''
		Pattern: regexp.MustCompile(`''(.*?)''`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("*") + m[1] + tool.Seal("*")
		},
	},
	{ // ==strike=={   }
		Pattern: regexp.MustCompile(`==(.*?)=={(.*?)}`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("~~") + m[1] + tool.Seal("~~ **") + m[2] + tool.Seal("**")
		},
	},
	{ // ==strike==
		Pattern: regexp.MustCompile(`==(.*?)==`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("~~") + m[1] + tool.Seal("~~")
		},
	},
	{ // ** list
		Pattern: regexp.MustCompile(`(?m)^(\*+)\s*`),
		Replace: func(m []string, tool convTool) string {
			level := len(m[1])
			var buffer strings.Builder
			for i := 1; i < level; i++ {
				buffer.WriteString("    ")
			}
			buffer.WriteString("* ")
			return buffer.String()
		},
	},
	{ // ++ numbered list
		Pattern: regexp.MustCompile(`(?m)^(\++)(\s*)`),
		Replace: func(m []string, tool convTool) string {
			level := len(m[1])
			var buffer strings.Builder
			for i := 1; i < level; i++ {
				buffer.WriteString("    ")
			}
			buffer.WriteString("1. ")
			buffer.WriteString(m[2])
			return tool.Seal(buffer.String())
		},
	},
	{ // ## section
		Pattern: regexp.MustCompile(`(?m)^(\!+)\s*`),
		Replace: func(m []string, tool convTool) string {
			switch len(m[1]) {
			case 4: // <h1>
				return tool.Seal("# ")
			case 3: // <h3>
				return tool.Seal("### ")
			case 2: // <h4>
				return tool.Seal("#### ")
			case 1: // <H5>
				return tool.Seal("##### ")
			default:
				return m[0]
			}
		},
	},
	{ // >> .... <<
		Pattern: regexp.MustCompile(`(?s)\n *>>(.*)<< *?\n`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("\n<p class=\"centering block\" align=\"center\">") + m[1] + tool.Seal(`</p>`)
		},
	},
	{ // :: item description
		Pattern: regexp.MustCompile(`(?m)^\s*::\s*`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("  * ")
		},
	},
	{ // :: item description
		Pattern: regexp.MustCompile(`(?m)^\s*:\s*`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("* ")
		},
	},
	{ // <<<< ... >>>> <h5>
		Pattern: regexp.MustCompile(`(?m)^<<<<(.*?)>>>>`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("##### ") + m[1]
		},
	},
	{ // <<<+ ... >>> <h4>
		Pattern: regexp.MustCompile(`(?m)^(<<<?)\+(.*?)>?>>`),
		Replace: func(m []string, tool convTool) string {
			if m[1] == "<<<" {
				return tool.Seal("#### "+tool.SectionHeader(1)) + m[2]
			} else {
				return tool.Seal("### "+tool.SectionHeader(0)) + m[2]
			}
		},
	},
	{ // <<< ... >>> <h4>
		Pattern: regexp.MustCompile(`(?m)^<<<(.*?)>>>`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("#### ") + m[1]
		},
	},
	{ // << ... >> <h3>
		Pattern: regexp.MustCompile(`(?m)^<<(.*?)>>`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal("### ") + m[1]
		},
	},
	{ // ||
		Pattern: regexp.MustCompile("(?s)\n\n(\\|\\|.*?)\n\n"),
		Replace: func(m []string, tool convTool) string {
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
				return ""
			}
			fmt.Fprintln(&buf)
			bar := tool.Seal("|")
			for _, c := range table[0] {
				fmt.Fprintf(&buf, "%s %s ", bar, strings.ReplaceAll(c, "\n", " "))
			}
			fmt.Fprintln(&buf)
			var tmp strings.Builder
			for i := 0; i < ncolumns; i++ {
				tmp.WriteString("|--")
			}
			fmt.Fprintln(&tmp)
			buf.WriteString(tool.Seal(tmp.String()))
			for _, line := range table[1:] {
				for _, c := range line {
					fmt.Fprintf(&buf, "%s %s ",
						bar,
						strings.ReplaceAll(c, "\n", " "))
				}
				fmt.Fprintln(&buf)
			}
			fmt.Fprintln(&buf)
			return buf.String()
		},
	},
	{ // ""
		Pattern: regexp.MustCompile("(?s)\n\"\"(.*?)\n\n"),
		Replace: func(m []string, tool convTool) string {
			return "\n" + blockQuote(m, tool) + "\n"
		},
	},
	{ // 6< >9
		Pattern: regexp.MustCompile(`(?s)6<(.*?)>9`),
		Replace: blockQuote,
	},
	{ // <blockquote></blockquote>
		Pattern: regexp.MustCompile(`(?s)\\?<blockquote\\?>(.*?)\\?</blockquote\\?>`),
		Replace: blockQuote,
	},
	{ // <any tag> </any tag>
		Pattern: regexp.MustCompile(`</?(?:(?:b)|(?:blockquote)|(?:i)|(?:tt)|(?:strike)|(?:strong)|(?:em)|(?:u)|(?:big)|(?:sup)|(?:sub)|(?:small)|(?:br)|(?:cite)|(?:code)|(?:del)|(?:dfn)|(?:hr)|(?:ins)|(?:kbd)|(?:q)|(?:s)|(?:samp)|(?:span)|(?:var)|(?:center))\b[^>]*>`),
		Replace: func(m []string, tool convTool) string {
			return tool.Seal(m[0])
		},
	},
}

var (
	rxVerb    = regexp.MustCompile("(?:`[\u0000-\u007E]`)|(?:8<)|(?:<pre>)")
	rxCommand = regexp.MustCompile(`(?s)\(\(.*?\)\)`)
)

func (ses *Session) SectionHeader(level int) string {
	for len(ses.SectionNo) <= level {
		ses.SectionNo = append(ses.SectionNo, 0)
	}
	ses.SectionNo = ses.SectionNo[:level+1]

	ses.SectionNo[level]++
	var buffer strings.Builder
	for _, v := range ses.SectionNo {
		fmt.Fprintf(&buffer, "%d.", v)
	}
	return buffer.String()
}

func (ses *Session) verb(text string) string {
	for {
		start := rxVerb.FindStringIndex(text)
		if len(start) <= 0 {
			return text
		}
		marker := text[start[0]:start[1]]
		switch marker {
		case "8<":
			marker = ">8"
		case "<pre>":
			marker = "</pre>"
		}
		end := strings.Index(text[start[1]:], marker)
		if end < 0 {
			return text
		}
		var buffer strings.Builder
		buffer.WriteString(text[:start[0]])
		body := text[start[1]:][:end]
		if strings.HasPrefix(body, "\n") {
			buffer.WriteString(ses.Seal("```" + body + "```"))
		} else {
			buffer.WriteString(ses.Seal("`` " + body + " ``"))
		}
		buffer.WriteString(text[start[1]:][end+len(marker):])
		text = buffer.String()
	}
}

func filterPattern(entries []fs.DirEntry, f func(string) bool) []fs.DirEntry {
	_entries := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if !f(entry.Name()) {
			continue
		}
		_entry := entry
		_entries = append(_entries, _entry)
	}
	return _entries
}

func sortTime(entries []fs.DirEntry) []fs.DirEntry {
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
	return entries
}

var isTxtSrc = regexp.MustCompile(`\.[tT][xX][tT]$`).MatchString

func (ses *Session) cmdRecentDays(countStr string) string {
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return err.Error()
	}
	entries, err := os.ReadDir(ses.WorkDir)
	if err != nil {
		return err.Error()
	}
	entries = filterPattern(entries, isTxtSrc)
	entries = sortTime(entries)

	var buffer strings.Builder
	buffer.WriteString("\n<!-- recentdays:begin -->\n")
	date := ""
	for _, entry := range entries {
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
		page := utils.WithoutExt(entry.Name())
		fmt.Fprintf(&buffer, "  - [%s](%s.md)\n", utils.ToSafeName(page), utils.ToSafeUrl(page))
	}
	buffer.WriteString("<!-- recentdays:end -->\n")
	return buffer.String()
}

var isDiarySrc = regexp.MustCompile(`^\(.*\.[tT][xX][tT]$`).MatchString

func (ses *Session) cmdRecentDiary(countStr string) string {
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return err.Error()
	}
	entries, err := os.ReadDir(ses.WorkDir)
	if err != nil {
		return err.Error()
	}
	entries = filterPattern(entries, isDiarySrc)
	entries = sortTime(entries)
	if len(entries) > count {
		entries = entries[:count]
	}
	var buffer strings.Builder
	buffer.WriteString("\n<!-- recentdiary:begin -->\n")
	for _, entry := range entries {
		page := utils.WithoutExt(entry.Name())
		fmt.Fprintf(&buffer, "- [%s](%s.md)\n", utils.ToSafeName(page), utils.ToSafeUrl(page))
	}
	buffer.WriteString("<!-- recentdiary:end -->\n")
	return buffer.String()
}

var rxNumber = regexp.MustCompile(`^\-([1-9][0-9]*)$`)

var safeKakuKakko = strings.NewReplacer(
	`[`, "\uFF3B",
	`]`, "\uFF3D",
)

func (ses *Session) cmdLs(argAll string) string {
	args := strings.Fields(argAll)
	//optionTime := false
	//optionReverse := false
	//optionLong := false
	count := 9999
	pattern := ""
loop:
	for i, arg1 := range args {
		switch arg1 {
		case "-t":
			//optionTime = true
		case "-r":
			//optionReverse = true
		case "-l":
			//optionLong = true
		default:
			if m := rxNumber.FindStringSubmatch(arg1); len(m) > 0 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					count = n
					continue
				}
			}
			pattern = strings.Join(args[i:], " ")
			break loop
		}
	}
	entries, err := os.ReadDir(ses.WorkDir)
	if err != nil {
		return err.Error()
	}
	if pattern != "" {
		pattern = safeKakuKakko.Replace(pattern) + ".txt"
		entries = filterPattern(entries, func(name string) bool {
			matched, err := filepath.Match(pattern, safeKakuKakko.Replace(name))
			return err != nil || matched
		})
	}
	if len(entries) > count {
		entries = entries[:count]
	}
	var buffer strings.Builder
	fmt.Fprintf(&buffer, "<!-- ls(%s):begin -->\n", argAll)
	for _, entry := range entries {
		page := utils.WithoutExt(entry.Name())
		fmt.Fprintf(&buffer, "- [%s](%s.md)\n", utils.ToSafeName(page), utils.ToSafeUrl(page))
	}
	buffer.WriteString("<!-- ls:end -->\n")
	return ses.Seal(buffer.String())
}

func (ses *Session) cmdComment(suffix string) string {
	suffix = strings.TrimLeft(suffix, " \t")
	suffix = strings.TrimPrefix(suffix, "-f")
	suffix = strings.TrimLeft(suffix, " \t")
	if suffix == "" {
		suffix = "0"
	} else {
		suffix, _, _ = strings.Cut(suffix, " ")
	}
	var buffer strings.Builder
	fmt.Fprintf(&buffer, "<!-- comment(%s):begin -->\n", suffix)

	fd, err := os.Open(filepath.Join(utils.WithoutExt(ses.Source)+".files", "comment."+suffix))
	if err != nil {
		buffer.WriteString("<!-- comment not found -->\n")
	} else {
		defer fd.Close()

		sc := bufio.NewScanner(fd)
		for sc.Scan() {
			line := sc.Text()
			field := strings.Split(line, "\t")
			if len(field) >= 3 {
				fmt.Fprintf(&buffer, "**%s** %s (%s)\n\n",
					field[1],
					strings.ReplaceAll(field[2], "^r^n", "  \n"),
					field[0])
			} else {
				fmt.Fprintf(&buffer, "<-- ignore: %#v -->", line)
			}
		}
	}
	buffer.WriteString("<!-- comment:end -->\n")
	return ses.Seal(buffer.String())
}

func makeFootnotePrefix(pageName string) string {
	sum := sha256.Sum256([]byte(pageName))
	return strings.ToLower(
		base32.StdEncoding.WithPadding(base32.NoPadding).
			EncodeToString(sum[:3]),
	)[:4]
}

func (ses *Session) MakeFootNote(desc string) string {
	if ses.FootNotePrefix == "" {
		ses.FootNotePrefix = makeFootnotePrefix(filepath.Base(ses.Source))
	}
	mark := fmt.Sprintf("[^%s%d]", ses.FootNotePrefix, len(ses.FootNote))
	ses.FootNote = append(ses.FootNote, desc)
	return mark
}

var rxDetag = strings.NewReplacer(
	`<`, `\<`,
	`>`, `\>`,
	`&`, `\&`,
)

func (ses *Session) convInline(text string) string {
	if !ses.CommandOnly {
		text = ses.verb(text)
		if ses.Debug {
			// fmt.Fprintf(os.Stderr, "Debug: verb: %s\n", text)
			for i, v := range ses.seals {
				fmt.Fprintf(os.Stderr, "%d: %#v\n", i, v)
			}
		}
		for _, c := range convTables {
			text = c.Conv(text, ses)
		}
		text = rxDetag.Replace(text)
	}
	text = rxCommand.ReplaceAllStringFunc(text, func(s string) string {
		cmdline := s[2 : len(s)-2]
		field := strings.Fields(cmdline)
		if len(field) >= 1 {
			arg := strings.TrimSpace(cmdline[len(field[0]):])
			switch field[0] {
			case "ref":
				url := strings.TrimLeft(arg, `" `)
				url = strings.TrimRight(url, `" `)
				return makeLink(url, url, ses)
			case "fn":
				s = ses.MakeFootNote(arg)
			case "comment":
				s = ses.cmdComment(arg)
			case "recentdays":
				s = ses.cmdRecentDays(arg)
			case "recentdiary":
				s = ses.cmdRecentDiary(arg)
			case "ls":
				s = ses.cmdLs(arg)
			case "lt":
				s = ses.Seal(`\<`)
			case "gt":
				s = ses.Seal(`\>`)
			case "amp":
				s = ses.Seal(`\&`)
			case "lp":
				s = ses.Seal(`(`)
			case "rp":
				s = ses.Seal(`)`)
			case "lb":
				s = ses.Seal(`[`)
			case "rb":
				s = ses.Seal(`]`)
			case "null":
				s = ""
			case "ll":
				s = ses.Seal(`((`)
			case "rr":
				s = ses.Seal(`))`)
			case "v":
				s = ses.Seal("&" + arg + ";")
			case "bq":
				s = ses.Seal("&#96;")
			case "br":
				s = ses.Seal("<br />")
			case "clear":
				s = ses.Seal("<br clear />")
			case "menubar", "adminmenu":
				if v := ses.MenuBar; v != "" {
					s = ses.Seal(v)
				} else {
					s = fmt.Sprintf("<!-- %s -->", s)
				}
			case "pagename":
				s = ses.Seal(strings.TrimSuffix(filepath.Base(ses.Source), ".md"))
			case "sitename":
				if ses.Setting != nil {
					if v, ok := ses.Setting["sitename"]; ok {
						s = ses.Seal(v)
						break
					}
				}
				fallthrough
			default:
				s = fmt.Sprintf("<!-- %s -->", s)
			}
		}
		return s
	})
	if len(ses.FootNote) > 0 {
		var buffer strings.Builder
		buffer.WriteString(text)
		buffer.Write([]byte{'\n', '\n'})
		for i, note := range ses.FootNote {
			fmt.Fprintf(&buffer, "[^%s%d]: %s\n", ses.FootNotePrefix, i, note)
		}
		text = buffer.String()
		ses.FootNote = ses.FootNote[:0]
	}
	return text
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

func (cfg Config) ConvFile(fname string, out io.Writer) error {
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

	title := utils.WithoutExt(filepath.Base(fname))
	if cfg.WorkDir == "" {
		cfg.WorkDir = "."
	}
	if cfg.TzFunc == nil {
		cfg.TzFunc = func(t time.Time) time.Time { return t }
	}
	session := &Session{
		Config: &cfg,
		Source: fname,
		Folder: title + ".files",
	}
	source := string(sourceBin)
	if !cfg.CommandOnly {
		source = preprocess(source)
	}
	source = session.convInline(source)
	source = session.Unseal(source)
	fmt.Fprintf(out, "<!-- timestamp: %s -->\n", stamp)
	_, err = io.WriteString(out, source)
	return err
}
