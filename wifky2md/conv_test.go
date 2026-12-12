package wifky2md

import (
	"testing"
)

func TestConv(t *testing.T) {
	tests := [][2]string{
		{
			"[text|http://example.com]",
			"[text](http://example.com)",
		},
		{
			"http://example.com/to{text}",
			"[text](http://example.com/to)",
		},
		{
			"[[text|PageName]]",
			"[text](PageName.md)",
		},
		{
			"[[PageName]]",
			"[PageName](PageName.md)",
		},
		{
			">>{PageName}{text}",
			"[text](PageName.md)",
		},
		{
			">>{Page}",
			"[Page](Page.md)",
		},
		{
			"<<{filename.jpg}{text}",
			"![text](./filename.jpg)",
		},
		{
			"<<{filename.jpg}",
			"![filename.jpg](./filename.jpg)",
		},
	}

	ses := newSession()
	for _, test1 := range tests {
		source := test1[0]
		expect := test1[1]
		result := ses.Unseal(ses.convInline(source))
		if expect != result {
			t.Fatalf("expect %v, but %v", expect, result)
		}
	}
}
