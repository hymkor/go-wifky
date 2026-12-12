package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func mains(args []string) error {
	if len(args) > 0 {
		return dump(args)
	} else {
		return restore()
	}
}

const timeLayout = "20060102150405"

func restore() error {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := sc.Text()
		stampStr, filename, ok := strings.Cut(line, "\t")
		if !ok {
			return fmt.Errorf("line seperator not found: %#v", line)
		}
		filename = filepath.FromSlash(filename)
		stamp, err := time.Parse(timeLayout, stampStr)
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

func dump(args []string) error {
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
					info.ModTime().Format(timeLayout),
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

func main() {
	if err := mains(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
