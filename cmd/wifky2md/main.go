package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hymkor/go-wifky/internal/utils"
	"github.com/hymkor/go-wifky/wifky2md"
)

var (
	flagOutput   = flag.Bool("O", false, "output BASE.md")
	flagDebug    = flag.Bool("D", false, "debug")
	flagSitename = flag.String("sitename", "((sitename))", "set sitename")
)

func main1(filename string) error {
	cfg := &wifky2md.Config{
		Debug: *flagDebug,
		Setting: map[string]string{
			"sitename": *flagSitename,
		},
	}
	if *flagOutput {
		newfn := utils.WithoutExt(filename) + ".md"
		fd, err := os.Create(newfn)
		if err != nil {
			return err
		}
		defer fd.Close()
		return cfg.ConvFile(filename, fd)
	}
	return cfg.ConvFile(filename, os.Stdout)
}

func mains(args []string) error {
	for _, arg := range args {
		files, err := filepath.Glob(arg)
		if err != nil || len(files) <= 0 {
			files = []string{arg}
		}
		for _, fn := range files {
			if err := main1(fn); err != nil {
				return err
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
