package bytealg

import (
	"runtime"
	"bytes"
	"math/rand"
	"testing"
)

func checkIndex(t *testing.T, tag string, a, b []byte) {
	t.Helper()
	origA := append([]byte(nil), a...)
	origB := append([]byte(nil), b...)
	got := Index(a, b)
	want := bytes.Index(a, b)
	if got != want {
		t.Fatalf("%s: Index(len(a)=%d, b=%q) = %d, want %d", tag, len(a), b, got, want)
	}
	if !bytes.Equal(a, origA) || !bytes.Equal(b, origB) {
		t.Fatalf("%s: input mutated", tag)
	}
}

func TestIndex(t *testing.T) {
	var maxLen = func() int { if runtime.GOARCH == "arm64" { return 32 }; return 63 }()
	// Deterministic pattern cases over every legal needle length.
	for blen := 2; blen <= maxLen; blen++ {
		needle := make([]byte, blen)
		for i := range needle {
			needle[i] = byte('a' + i%26)
		}
		for _, pos := range []int{0, 1, 15, 16, 31, 32, 63, 64, 100} {
			hay := make([]byte, pos+blen+40)
			for i := range hay {
				hay[i] = 'A'
			}
			copy(hay[pos:], needle)
			checkIndex(t, "pos", hay, needle)
			noMatch := append([]byte(nil), needle...)
			noMatch[blen-1] ^= 0x01
			checkIndex(t, "no-match", hay, noMatch)
			if blen >= 3 {
				checkIndex(t, "prefix", hay, needle[:blen-1])
			}
		}
		// Equal-length haystack and needle (within the caller domain len(a) >= len(b)).
		eq := append([]byte(nil), needle...)
		checkIndex(t, "equal-match", eq, needle)
		eq[blen-1] ^= 0x01
		checkIndex(t, "equal-mismatch", eq, needle)
		// Overlapping matches ("aaa" in "aaaaa").
		checkIndex(t, "overlap", bytes.Repeat([]byte("a"), 50), bytes.Repeat([]byte("a"), blen))
		// Needle all same byte present/absent.
		all := bytes.Repeat([]byte{0xEE}, 40+blen)
		copy(all[7:], bytes.Repeat([]byte{0x11}, blen))
		checkIndex(t, "same-byte", all, bytes.Repeat([]byte{0x11}, blen))
		checkIndex(t, "same-byte-absent", all, bytes.Repeat([]byte{0x22}, blen))
	}
	// Random cases with unaligned slices.
	rng := rand.New(rand.NewSource(0x1dce))
	base := make([]byte, 1024)
	for iter := 0; iter < 1500; iter++ {
		rng.Read(base)
		off := rng.Intn(32)
		blen := 2 + rng.Intn(maxLen-1)
		alen := blen + rng.Intn(300)
		a := base[off : off+alen]
		needle := make([]byte, blen)
		for i := range needle {
			needle[i] = base[rng.Intn(len(base))]
		}
		if rng.Intn(2) == 0 && alen >= blen {
			pos := rng.Intn(alen - blen + 1)
			copy(a[pos:], needle)
		}
		checkIndex(t, "random", a, needle)
	}
}

var sinkIndex int

func BenchmarkIndex(b *testing.B) {
	hay := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 100)
	needle := []byte("lazy")
	b.SetBytes(int64(len(hay)))
	b.ResetTimer()
	n := 0
	for i := 0; i < b.N; i++ {
		n = Index(hay, needle)
	}
	sinkIndex = n
}
