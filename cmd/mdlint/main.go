package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	flagVerbose = flag.Bool("v", false, "Verbose")

	rxAnchor = regexp.MustCompile(`\[.+?\]\(([^\)]+?)\)`)

	decodeFname = strings.NewReplacer(
		"%5B", "[",
		"%5D", "]",
		"%28", "(",
		"%29", ")",
		"%20", " ",
	)
)

func run(fname string) error {
	fd, err := os.Open(fname)
	if err != nil {
		return err
	}
	defer fd.Close()

	dir := filepath.Dir(fname)

	sc := bufio.NewScanner(fd)
	for sc.Scan() {
		line := sc.Text()
		matches := rxAnchor.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if strings.HasPrefix(m[1], "http") {
				continue
			}
			if strings.HasSuffix(m[1], ".md") {
				continue
			}
			url := filepath.Clean(decodeFname.Replace(m[1]))
			fullpath := filepath.Join(dir, url)
			_, err := os.Stat(fullpath)
			if err != nil {
				if os.IsNotExist(err) {
					if *flagVerbose {
						fmt.Printf("%s: ", fname)
					}
					fmt.Println(url)
					// fmt.Printf("%s\n on %s\n", url, fname)
				} else {
					fmt.Fprintf(os.Stderr, "! %s: %s on %s\n", fullpath, err.Error(), fname)
				}
			}
		}
	}
	return sc.Err()
}

func mains(args []string) error {
	for _, arg := range args {
		files, err := filepath.Glob(arg)
		if err != nil || len(files) <= 0 {
			files = []string{arg}
		}
		for _, fname := range files {
			/*
				base := filepath.Base(fname)
				if strings.EqualFold(base, "RecentPage.md") ||
					strings.EqualFold(base, "IndexPage.md") {
					continue
				}
			*/
			err := run(fname)
			if err != nil {
				return fmt.Errorf("%s: %w", fname, err)
			}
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
