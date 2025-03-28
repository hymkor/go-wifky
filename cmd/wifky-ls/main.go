package main

import (
	"fmt"
	"os"

	"github.com/hymkor/go-wifky"
)

func mains(args []string) error {
	for _, s := range args {
		contents, err := wifky.ReadDir(s)
		if err != nil {
			return err
		}
		for pageName, contents := range contents.Pages {
			fmt.Printf("\"%s\" -> %s\n", wifky.SafeName(pageName), contents.Source)
			if contents.Assets != nil {
				for assetName, src := range contents.Assets {
					fmt.Printf("  \"%s\" -> %s\n", wifky.SafeName(assetName), src)
				}
			}
		}
		for _, fn := range contents.Misc {
			fmt.Println("passed:", fn)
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
