package wifky2fs

import (
	"testing"
)

func TestUnpackHex(t *testing.T) {
	text, rest, err := unpackHex("e69716f637e2d616e6")
	if err != nil {
		t.Fatalf("%s/%s: %s\n", text, rest, err.Error())
		return
	}
	if string(text) != "nyaos.man" || rest != "" {
		t.Fatalf("expect nyaos.man but '%s' and rest is '%s'\n", text, rest)
	}
	// println(text, rest)
}

func TestFnameToTitle(t *testing.T) {
	tests := []struct {
		Source string
		Expect []string
	}{
		{
			Source: "e69716f637e2d616e6",
			Expect: []string{"nyaos.man"},
		},
		{
			Source: "e69716f637e2d616e6__e69716f637e2d616e6",
			Expect: []string{"nyaos.man", "nyaos.man"},
		},
	}

	for _, tc := range tests {
		result, err := fnameToTitle(tc.Source, func(b []byte) ([]byte, error) { return b, nil })
		if err != nil {
			t.Fatalf("%s: %s", tc.Source, err.Error())
		}
		if len(result) != len(tc.Expect) {
			t.Fatalf("%s: Expect %v, but %v", tc.Source, tc.Expect, result)
		}
		for i, _ := range tc.Expect {
			if tc.Expect[i] != result[i] {
				t.Fatalf("%s: Expect %v, but %v", tc.Source, tc.Expect, result)
			}
		}
	}
}
