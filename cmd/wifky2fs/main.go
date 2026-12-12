package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"

	"github.com/hymkor/go-wifky/wifky2fs"
	"github.com/hymkor/go-wifky/wifky2md"
)

func mains(args []string, eucJp bool) error {
	if len(args) != 2 {
		return fmt.Errorf("Usage: %s SOURCE-DIR DESTINATE-DIR", os.Args[0])
	}
	var decoder *encoding.Decoder
	if eucJp {
		decoder = japanese.EUCJP.NewDecoder()
	} else {
		decoder = encoding.Nop.NewDecoder()
	}

	return wifky2fs.ListDir(args[0], decoder.Bytes, func(fn string, titles []string) error {
		defer fmt.Fprintln(os.Stderr)

		fmt.Fprint(os.Stderr, fn)
		fullpath := filepath.Join(args[0], fn)
		result, err := wifky2fs.CopyOneFile(
			fullpath, titles, args[1], decoder.Reader)
		if err != nil {
			fmt.Fprintln(os.Stderr)
			return fmt.Errorf("CopyOneFile(%#v): %w",err)
		}
		fmt.Fprintf(os.Stderr, " (%s) \n--> %s\n",
			result.OrgInfo.ModTime().Format("2006-01-02 15:04:05"),
			result.NewName)
		if len(titles) != 1 {
			return nil
		}
		markdown := wifky2md.WithoutExt(result.NewName) + ".md"
		fd, err := os.Create(markdown)
		if err != nil {
			return fmt.Errorf("os.Create(%#v): %w", markdown, err)
		}
		defer fd.Close()
		fmt.Fprintf(os.Stderr, "--> %s\n", markdown)
		fmt.Fprintf(fd,"## %s\n\n", titles[0])
		fmt.Fprintf(fd,"<!-- source: %s -->\n", filepath.Base(fn))
		return wifky2md.ConvFile(result.NewName, fd)
	})
}

func main() {
	if err := mains(os.Args[1:], true); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
