package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hymkor/struct2flag"
)

func main() {
	var cfg Config
	struct2flag.BindDefault(&cfg)
	flag.Parse()
	if err := cfg.Run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
