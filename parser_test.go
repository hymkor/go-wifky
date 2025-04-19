package wifky

import (
	"testing"
)

func TestVerb(t *testing.T) {
	source := NewHtm(`8<
ahaha
ihihi
>8

<pre>
ahaha
ihihi
</pre>`)
	result := source.callVerbatim().String()
	expect := `<pre>
ahaha
ihihi
</pre>

<pre>
ahaha
ihihi
</pre>`
	if expect != result {
		t.Fatalf("expect %#v but %#v", expect, result)
	}
}

func TestCallBlockHtml(t *testing.T) {
	source := NewHtm(`6<
Nihongo
ahaha
>9

<blockquote>
ihihi
</blockquote>`)
	result := source.callBlockHtml().String()
	expect := `<blockquote class="block">
Nihongo
ahaha
</blockquote>

<blockquote class="block">
ihihi
</blockquote>`
	if expect != result {
		t.Fatalf("expect %#v but %#v", expect, result)
	}
}
