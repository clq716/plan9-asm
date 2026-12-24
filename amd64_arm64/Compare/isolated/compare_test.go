package bytealg

import (
	"bytes"
	"math/rand"
	"testing"
)

func checkCompare(t *testing.T, tag string, a, b []byte) {
	t.Helper()
	origA := append([]byte(nil), a...)
	origB := append([]byte(nil), b...)
	got := Compare(a, b)
	want := bytes.Compare(a, b)
	if got != want {
		t.Fatalf("%s: Compare(len %d, len %d) = %d, bytes.Compare = %d", tag, len(a), len(b), got, want)
	}
	if got != 0 && got != -1 && got != 1 {
		t.Fatalf("%s: Compare returned %d, want -1/0/1", tag, got)
	}
	if !bytes.Equal(a, origA) || !bytes.Equal(b, origB) {
		t.Fatalf("%s: input mutated", tag)
	}
	// antisymmetry
	if rev := Compare(b, a); rev != -got {
		t.Fatalf("%s: Compare(b,a) = %d, want %d", tag, rev, -got)
	}
}

func TestCompare(t *testing.T) {
	checkCompare(t, "empty-empty", nil, nil)
	checkCompare(t, "empty-vs-a", nil, []byte("a"))
	checkCompare(t, "a-vs-empty", []byte("a"), nil)
	checkCompare(t, "empty-vs-long", []byte{}, bytes.Repeat([]byte{1}, 100))
	checkCompare(t, "same-slice", []byte("identical"), []byte("identical"))
	same := []byte("same-pointer-content")
	checkCompare(t, "same-pointer", same, same)

	sizes := []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 48, 63, 64, 65, 66, 127, 128, 129, 255, 256, 257, 512, 1000}
	for _, n := range sizes {
		a := make([]byte, n)
		b := make([]byte, n)
		for i := range a {
			a[i] = byte(i*37 + 11)
			b[i] = a[i]
		}
		checkCompare(t, "equal", a, b)
		// different lengths, common prefix
		checkCompare(t, "prefix-short", a, b[:n-1])
		checkCompare(t, "prefix-long", a[:n-1], b)
		for _, pos := range []int{0, n / 2, n - 1} {
			c := append([]byte(nil), b...)
			c[pos] ^= 0x80
			checkCompare(t, "diff", a, c)
		}
		// differing length and differing byte
		if n > 1 {
			c := append([]byte(nil), b[:n-1]...)
			c[0] ^= 1
			checkCompare(t, "prefix-diff", a, c)
		}
	}

	// Different alignments inside a parent allocation.
	base := make([]byte, 4096)
	for i := range base {
		base[i] = byte(i)
	}
	x := base[1024:2048]
	y := base[1025:2049]
	checkCompare(t, "unaligned", x, y)
	checkCompare(t, "unaligned-equal-window", x, base[1024:2048])

	rng := rand.New(rand.NewSource(20261223))
	for iter := 0; iter < 500; iter++ {
		la := rng.Intn(180)
		lb := rng.Intn(180)
		a := make([]byte, la)
		b := make([]byte, lb)
		rng.Read(a)
		rng.Read(b)
		switch iter % 5 {
		case 0:
			m := la
			if lb < m {
				m = lb
			}
			copy(b[:m], a[:m])
		case 1:
			b = append([]byte(nil), a...)
		case 2:
			if len(b) > 0 {
				b[rng.Intn(len(b))] = a[0] + 1
			}
		}
		checkCompare(t, "random", a, b)
	}
}

var sinkCompare int

func BenchmarkCompare(b *testing.B) {
	a := make([]byte, 1024)
	c := make([]byte, 1024)
	for i := range a {
		a[i] = byte(i)
		c[i] = byte(i)
	}
	c[len(c)-1] ^= 1
	b.SetBytes(int64(len(a)))
	b.ResetTimer()
	r := 0
	for i := 0; i < b.N; i++ {
		r = Compare(a, c)
	}
	sinkCompare = r
}
