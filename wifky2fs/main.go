package wifky2fs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/text/encoding"
)

var ErrInvalidLength = errors.New("Invalid hex length")

func unpackHex(src string) ([]byte, string, error) {
	b := make([]byte, 0, len(src)/2+1)
	lastValue := 0
	var i int
	for i = 0; i < len(src); i++ {
		index := strings.IndexByte("00112233445566778899aAbBcCdDeEfF", src[i])
		if index < 0 {
			if i%2 != 0 {
				return nil, "", ErrInvalidLength
			}
			return b, src[i:], nil
		}
		index >>= 1
		if i%2 == 0 {
			lastValue = index
		} else {
			b = append(b, byte(lastValue|(index<<4)))
		}
	}
	return b, "", nil
}

var rxFilename = regexp.MustCompile(
	`^((?:[0-9a-fA-F][0-9a-fA-F])+)(?:\_\_((?:[0-9a-fA-F][0-9a-fA-F])+))?$`)

func fnameToTitle(fname string, decoder func([]byte) ([]byte, error)) ([]string, error) {
	m := rxFilename.FindStringSubmatch(fname)
	if m == nil {
		return nil, errors.New("not contents")
	}
	result := make([]string, 0, 2)
	for _, m1 := range m[1:] {
		b, _, err := unpackHex(m1)
		if err != nil {
			return nil, err
		}
		b, err = decoder(b)
		if err != nil {
			return nil, fmt.Errorf("%s, %w", m1, err)
		}
		result = append(result, string(b))
	}
	for len(result) > 0 && result[len(result)-1] == "" {
		result = result[:len(result)-1]
	}
	return result, nil
}

var sani = strings.NewReplacer(
	"<", "\uFF1C",
	">", "\uFF1E",
	":", "\uFF1A",
	"\"", "\u201D",
	"/", "\uFF0F",
	"\\", "\uFFE5",
	"|", "\uFF5C",
	"?", "\uFF1F",
	"*", "\uFF0A",
	"\x00", "\u2400",
)

func sanitize(s []string) []string {
	r := make([]string, 0, len(s))
	for _, s1 := range s {
		r = append(r, sani.Replace(s1))
	}
	return r
}

func ListDir(dir string, decoder func([]byte) ([]byte, error), yield func(fn string, title []string) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fname := entry.Name()
		titles, err := fnameToTitle(fname, decoder)
		if err != nil {
			continue
		}
		if err := yield(fname, sanitize(titles)); err != nil {
			return err
		}
	}
	return nil
}

type CopyResult struct {
	NewName string
	OrgInfo fs.FileInfo
}

func CopyOneFile(fname string,
	titles []string,
	destinate string,
	decoder func(io.Reader) io.Reader) (*CopyResult, error) {

	r, err := os.Open(fname)
	if err != nil {
		return nil, fmt.Errorf("CopyOneFile: os.Open(%#v): %w", fname, err)
	}
	defer r.Close()

	stat, err := r.Stat()
	if err != nil {
		return nil, fmt.Errorf("CopyOneFile: stat(%#v): %w", fname, err)
	}
	stamp := stat.ModTime()

	if len(titles) == 2 {
		dir := filepath.Join(destinate, titles[0]+".files")
		if stat, err := os.Stat(dir); err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("os.Stat: %w", err)
			}
			if err := os.Mkdir(dir, 777); err != nil {
				return nil, fmt.Errorf("os.Mkdir: %w", err)
			}
		} else if !stat.IsDir() {
			return nil, fmt.Errorf("%s: a not directory file exists", dir)
		}
		newFname := filepath.Join(dir, titles[1])
		w, err := os.Create(newFname)
		if err != nil {
			return nil, fmt.Errorf("os.Create(%#v): %w", newFname, err)
		}
		if strings.HasPrefix(titles[1], "comment.") {
			_, err = io.Copy(w, decoder(r))
		} else {
			_, err = io.Copy(w, r)
		}
		w.Close()
		os.Chtimes(newFname, stamp, stamp)
		return &CopyResult{
			NewName: newFname,
			OrgInfo: stat,
		}, err
	}
	newFname := filepath.Join(destinate, titles[0]+".txt")
	w, err := os.Create(newFname)
	if err != nil {
		return nil, fmt.Errorf("CopyOneFile(%#v): %w", newFname, err)
	}
	_, err = io.Copy(w, decoder(r))
	w.Close()
	os.Chtimes(newFname, stamp, stamp)
	return &CopyResult{
		NewName: newFname,
		OrgInfo: stat,
	}, err
}

func ConvFiles(srcDir, dstDir string, decoder *encoding.Decoder, log io.Writer) ([]*CopyResult, error) {
	resultSet := []*CopyResult{}

	err := ListDir(srcDir, decoder.Bytes, func(fn string, titles []string) error {
		fullpath := filepath.Join(srcDir, fn)
		result, err := CopyOneFile(
			fullpath, titles, dstDir, decoder.Reader)
		if err != nil {
			return fmt.Errorf("CopyOneFile(%#v): %w", err)
		}
		fmt.Fprintf(log, "%s --> %s\n", fullpath, result.NewName)
		if len(titles) == 1 {
			resultSet = append(resultSet, result)
		}
		return nil
	})
	return resultSet, err
}
