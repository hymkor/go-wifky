package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"

	"github.com/hymkor/go-wifky/internal/utils"
	"github.com/hymkor/go-wifky/wifky2fs"
	"github.com/hymkor/go-wifky/wifky2md"
)

type Config struct {
	Verbose     bool   `flag:"v,Make verbose mode"`
	EucJp       bool   `flag:"eucjp,Read sources as euc-jp"`
	Utc         bool   `flag:"utc,Use UTC"`
	MenuBar     string `flag:"menubar,text in menubar"`
	NgList      string `flag:"nglist,url list files to disable"`
	NoTitle     bool   `flag:"notitle,do not insert page header"`
	CommandOnly bool   `flag:"command-only,Use ((syntax)) only"`
	ReplaceUrl  string `flag:"replace-url,filename of url replace list"`

	FrontPageToREADME bool `flag:"frontpage-to-readme,Replace FromPage to README.md"`
	setting           map[string]string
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
	redirect := map[string]string{}
	if cfg.FrontPageToREADME {
		redirect["FrontPage"] = "README"
	}

	var err error
	cfg.setting, err = readSetting(args[0], decoder.Bytes)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		cfg.setting = map[string]string{}
	}

	rs, err := wifky2fs.ConvFiles(args[0], args[1], decoder, redirect, log)
	if err != nil {
		return err
	}
	return cfg.MakeMarkdowns(rs, log)
}

func (cfg Config) MakeMarkdowns(resultSet []*wifky2fs.Result, log io.Writer) error {
	tzfunc := (time.Time).Local
	if cfg.Utc {
		tzfunc = (time.Time).UTC
	}
	redirect := map[string]string{}
	if cfg.FrontPageToREADME {
		redirect["FrontPage"] = "README"
	}
	nglist := []string{}
	if cfg.NgList != "" {
		fd, err := os.Open(cfg.NgList)
		if err != nil {
			return err
		}
		sc := bufio.NewScanner(fd)
		for sc.Scan() {
			text := strings.TrimSpace(sc.Text())
			if len(text) > 0 {
				nglist = append(nglist, text)
			}
		}
		err = fd.Close()
		if _err := sc.Err(); _err != nil {
			return fmt.Errorf("bufio.Scanner error: %w", _err)
		}
		if err != nil {
			return fmt.Errorf("nglist error: %w", err)
		}
	}
	var replacer *strings.Replacer
	if cfg.ReplaceUrl != "" {
		var err error
		replacer, err = readReplace(cfg.ReplaceUrl)
		if err != nil {
			return err
		}
	}

	for _, result := range resultSet {
		markdown := utils.WithoutExt(result.NewPath) + ".md"
		fd, err := os.Create(markdown)
		if err != nil {
			return fmt.Errorf("os.Create(%#v): %w", markdown, err)
		}
		fmt.Fprintf(log, "%s --> %s\n", result.NewPath, markdown)
		section := utils.WithoutExt(filepath.Base(result.NewPath))
		if !cfg.NoTitle &&
			!strings.EqualFold(section, "Header") &&
			!strings.EqualFold(section, ".Header") &&
			!strings.EqualFold(section, "Sidebar") &&
			!strings.EqualFold(section, ".Sidebar") {
			fmt.Fprintf(fd, "## %s\n\n", section)
		}
		fmt.Fprintf(fd, "<!-- source: %s -->\n", result.OrgInfo.Name())
		err = wifky2md.Config{
			WorkDir:     filepath.Dir(result.NewPath),
			TzFunc:      tzfunc,
			Redirect:    redirect,
			Setting:     cfg.setting,
			MenuBar:     cfg.MenuBar,
			NgList:      nglist,
			CommandOnly: cfg.CommandOnly,
			ReplaceUrl:  replacer,
		}.ConvFile(result.NewPath, fd)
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
