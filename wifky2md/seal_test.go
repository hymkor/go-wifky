package wifky2md

import (
	"testing"
)

func TestSeal(t *testing.T) {
	ses := new(Session)
	const src1 = "hogehoge"
	const src2 = "uhahaha"
	source := ses.Seal(src1) + ses.Seal(src2)
	result := ses.Unseal(source)
	expect := src1 + src2
	if result != expect {
		t.Fatalf("expect %v, but %v", expect, result)
	}
}
