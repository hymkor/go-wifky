package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func mains(args []string, utc bool) error {
	var loc *time.Location
	if utc {
		loc = time.UTC
	} else {
		loc = time.Local
	}
	if len(args) > 0 {
		return dump(args, loc)
	} else {
		return restore(loc)
	}
}

const timeLayout = "20060102150405"

func restore(loc *time.Location) error {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := sc.Text()
		stampStr, filename, ok := strings.Cut(line, "\t")
		if !ok {
			return fmt.Errorf("line seperator not found: %#v", line)
		}
		filename = filepath.FromSlash(filename)
		stamp, err := time.ParseInLocation(timeLayout, stampStr, loc)
		if err != nil {
			return fmt.Errorf("%w: %#v", err)
		}
		fmt.Println(line)
		err = os.Chtimes(filename, stamp, stamp)
		if err != nil {
			return fmt.Errorf("os.ChTimes(%#v,%#v..): %w", filename, stamp, err)
		}
	}
	return sc.Err()
}

func dump(args []string, loc *time.Location) error {
	for _, dirName := range args {
		err := filepath.WalkDir(
			dirName,
			func(path string, d fs.DirEntry, _ error) error {
				if d.IsDir() {
					return nil
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				fmt.Printf("%s\t%s\n",
					info.ModTime().In(loc).Format(timeLayout),
					filepath.ToSlash(path))
				return nil
			},
		)
		if err != nil {
			return err
		}
	}
	return nil
}

var flagUTC = flag.Bool("utc", false, "UTC")

func main() {
	flag.Parse()
	if err := mains(flag.Args(), *flagUTC); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
