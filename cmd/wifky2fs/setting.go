package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

var carret = strings.NewReplacer(
	"^r", "\r",
	"^n", "\n",
	"^^", "^",
)

func readSetting(dir string, decoder func([]byte) ([]byte, error)) (map[string]string, error) {
	fname := filepath.Join(dir, "index.cgi")
	fd, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	defer fd.Close()

	sc := bufio.NewScanner(fd)
	setting := make(map[string]string)
	for sc.Scan() {
		bin := sc.Bytes()
		if bin, err = decoder(bin); err != nil {
			return nil, err
		}
		line := string(bin)
		line = strings.TrimPrefix(line, "#")
		name, value, ok := strings.Cut(line, "\t")
		if ok {
			value = carret.Replace(value)
			setting[name] = value
		}
	}
	return setting, nil
}
