package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	flagRecent = flag.Bool("r", false, "Recent Mode")
	flagUtc    = flag.Bool("utc", false, "Use UTC")
)

func toSafeName(s string) string {
	s = strings.ReplaceAll(s, "[", "&#x005B;")
	s = strings.ReplaceAll(s, "]", "&#x005D;")
	s = strings.ReplaceAll(s, " ", "&#x0020;")
	return s
}

func toSafeUrl(s string) string {
	s = strings.ReplaceAll(s, "[", "%5B")
	s = strings.ReplaceAll(s, "]", "%5D")
	s = strings.ReplaceAll(s, " ", "%20")
	return s
}

func mains(args []string) error {
	if *flagRecent {
		fmt.Print("## RecentPage\n\n")
	} else {
		fmt.Print("## IndexPage\n\n")
	}
	tzfunc := (time.Time).Local
	if *flagUtc {
		tzfunc = (time.Time).UTC
	}
	for _, dirName := range args {
		entries, err := os.ReadDir(dirName)
		if err != nil {
			return err
		}
		if *flagRecent {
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
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			ext := filepath.Ext(name)
			if !strings.EqualFold(ext, ".md") {
				continue
			}
			title := name[:len(name)-len(ext)]

			var tm time.Time
			info, err := entry.Info()
			if err == nil {
				tm = info.ModTime()
			}
			fmt.Printf("- %[1]s [%s](%s.md)\n",
				tzfunc(tm).Format("2006/01/02 15:04:05"),
				toSafeName(title),
				toSafeUrl(title))
		}
	}
	return nil
}

func main() {
	flag.Parse()
	if err := mains(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
