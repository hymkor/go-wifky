package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var flagN = flag.Uint("n", 5, "number of articles")

func mains(args []string) error {
	filenames := make([]string, 0, len(args))
	for _, arg := range args {
		fnames, err := filepath.Glob(arg)
		if err != nil || len(fnames) <= 0 {
			fnames = []string{arg}
		}
		filenames = append(filenames, fnames...)
	}

	for i := len(filenames) - 1; i >= 0 && i >= len(filenames)-int(*flagN); i-- {
		fmt.Fprintln(os.Stderr, filenames[i])
		bin, err := os.ReadFile(filenames[i])
		if err != nil {
			return err
		}
		os.Stdout.Write(bin)
		os.Stdout.Write([]byte{'\n'})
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
