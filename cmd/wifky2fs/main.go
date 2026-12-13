package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"

	"github.com/hymkor/go-wifky/wifky2fs"
	"github.com/hymkor/go-wifky/wifky2md"
)

var (
	flagVerbose = flag.Bool("v", false, "Make verbose mode")
	flagEucJp   = flag.Bool("eucjp", false, "Read sources as euc-jp")
)

func mains(args []string, eucJp bool, verbose bool) error {
	if len(args) != 2 {
		return fmt.Errorf("Usage: %s SOURCE-DIR DESTINATE-DIR", os.Args[0])
	}
	var decoder *encoding.Decoder
	if eucJp {
		decoder = japanese.EUCJP.NewDecoder()
	} else {
		decoder = encoding.Nop.NewDecoder()
	}
	var log io.Writer = io.Discard
	if verbose {
		log = os.Stderr
	}

	results := []*wifky2fs.CopyResult{}

	err := wifky2fs.ListDir(args[0], decoder.Bytes, func(fn string, titles []string) error {
		fullpath := filepath.Join(args[0], fn)
		result, err := wifky2fs.CopyOneFile(
			fullpath, titles, args[1], decoder.Reader)
		if err != nil {
			return fmt.Errorf("CopyOneFile(%#v): %w", err)
		}
		fmt.Fprintf(log, "%s --> %s\n", fullpath, result.NewName)
		if len(titles) == 1 {
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, result := range results {
		markdown := wifky2md.WithoutExt(result.NewName) + ".md"
		fd, err := os.Create(markdown)
		if err != nil {
			return fmt.Errorf("os.Create(%#v): %w", markdown, err)
		}
		fmt.Fprintf(log, "%s --> %s\n", result.NewName, markdown)
		fmt.Fprintf(fd, "## %s\n\n", wifky2md.WithoutExt(filepath.Base(result.NewName)))
		fmt.Fprintf(fd, "<!-- source: %s -->\n", result.OrgInfo.Name())
		err = wifky2md.ConvFile(result.NewName, fd)
		fd.Close()
		if err != nil {
			return err
		}
		tm := result.OrgInfo.ModTime()
		err = os.Chtimes(markdown, tm, tm)
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	flag.Parse()
	if err := mains(flag.Args(), *flagEucJp, *flagVerbose); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
