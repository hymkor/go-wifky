package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"

	"github.com/hymkor/go-wifky/internal/utils"
	"github.com/hymkor/go-wifky/wifky2fs"
	"github.com/hymkor/go-wifky/wifky2md"
)

type Config struct {
	Verbose bool `flag:"v,Make verbose mode"`
	EucJp   bool `flag:"eucjp,Read sources as euc-jp"`
}

func (cfg Config) Run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("Usage: %s SOURCE-DIR DESTINATE-DIR", os.Args[0])
	}
	var log io.Writer = io.Discard
	if cfg.Verbose {
		log = os.Stderr
	}
	var decoder *encoding.Decoder
	if cfg.EucJp {
		decoder = japanese.EUCJP.NewDecoder()
	} else {
		decoder = encoding.Nop.NewDecoder()
	}
	rs, err := wifky2fs.ConvFiles(args[0], args[1], decoder, log)
	if err != nil {
		return err
	}
	return MakeMarkdowns(rs, log)
}

func MakeMarkdowns(resultSet []*wifky2fs.Result, log io.Writer) error {
	for _, result := range resultSet {
		markdown := utils.WithoutExt(result.NewPath) + ".md"
		fd, err := os.Create(markdown)
		if err != nil {
			return fmt.Errorf("os.Create(%#v): %w", markdown, err)
		}
		fmt.Fprintf(log, "%s --> %s\n", result.NewPath, markdown)
		section := utils.WithoutExt(filepath.Base(result.NewPath))
		if !strings.EqualFold(section, "Header") &&
			!strings.EqualFold(section, "Sidebar") {
			fmt.Fprintf(fd, "## %s\n\n", section)
		}
		fmt.Fprintf(fd, "<!-- source: %s -->\n", result.OrgInfo.Name())
		err = wifky2md.ConvFile(result.NewPath, filepath.Dir(result.NewPath), fd)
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
