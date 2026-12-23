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
		{
			"foo\n<blockquote>\nAHAHA\nIHIHI\n</blockquote>\nbar",
			"foo\n> AHAHA\n> IHIHI\nbar",
		},
		{
			"foo\n6<\nAHAHA\nIHIHI\n>9\nbar",
			"foo\n> AHAHA\n> IHIHI\nbar",
		},
		{
			"foo\n\"\"AHAHA\nIHIHI\n\nbar",
			"foo\n> AHAHA\n> IHIHI\nbar",
		},
		{
			">>{FrontPage}",
			"[FrontPage](README.md)",
		},
		{
			"```<<{…}```",
			"`` <<{…} ``",
		},
		{
			"\n<<+ FOO>>\n\n<<<+ BAR>>>\n\n",
			"\n### 1. FOO\n\n#### 1.1. BAR\n\n",
		},
	}

	ses := newSession()
	ses.Redirect = map[string]string{
		"FrontPage": "README",
	}
	for _, test1 := range tests {
		source := test1[0]
		expect := test1[1]
		result := ses.Unseal(ses.convInline(source))
		if expect != result {
			t.Fatalf("expect %#v, but %#v", expect, result)
		}
	}
}
