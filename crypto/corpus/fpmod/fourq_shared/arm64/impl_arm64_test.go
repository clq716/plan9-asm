package fourq

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: fpMod}}

// The one operand for which amd64 returns something else (1) than the Go version.
func TestPortAllOnes(t *testing.T) {
	c := portElt(^uint64(0), ^uint64(0))
	want := c
	refFn(&want)
	if fpMod(&c); c != want {
		t.Fatalf("got %x want %x", c, want)
	}
}
