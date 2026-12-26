package runtime

import (
	"math/rand"
	"testing"
)

// Resobjs_t mirrors the upstream biscuit type ([24]uint32; see upstream
// os_linux.go:3544 "biscuit allocates from 24 size classes").
type Resobjs_t [24]uint32

// Reference: per-element signed dword compare a[i] > b[i], bit i set in the
// returned mask (the asm uses PCMPGTL + PMOVMSKB over six 16-byte chunks).
func mirror(a, b *Resobjs_t) uint {
	var m uint
	for i := 0; i < 24; i++ {
		if int32(a[i]) > int32(b[i]) {
			m |= 1 << i
		}
	}
	return m
}

func TestObjscmp(t *testing.T) {
	rng := rand.New(rand.NewSource(2837502))
	for i := 0; i < 128; i++ {
		var a, b Resobjs_t
		for j := range a {
			a[j] = rng.Uint32()
			b[j] = rng.Uint32()
		}
		want := mirror(&a, &b)
		if got := Objscmp(&a, &b); got != want {
			t.Fatalf("case %d: got %#x want %#x", i, got, want)
		}
	}
	var a, b Resobjs_t
	if got := Objscmp(&a, &a); got != 0 {
		t.Fatalf("equal arrays: got %#x want 0", got)
	}
	for j := range a {
		a[j] = 10
		b[j] = 5
	}
	if got := Objscmp(&a, &b); got != 0xFFFFFF {
		t.Fatalf("a>b everywhere: got %#x want 0xffffff", got)
	}
}

func BenchmarkObjscmp(b *testing.B) {
	var aa, bb Resobjs_t
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Objscmp(&aa, &bb)
	}
}
