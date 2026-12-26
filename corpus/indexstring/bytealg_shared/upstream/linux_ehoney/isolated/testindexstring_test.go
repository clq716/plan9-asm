package bytealg

import (
	"runtime"
	"math/rand"
	"strings"
	"testing"
)

func checkIndexString(t *testing.T, tag string, a, b string) {
	t.Helper()
	got := IndexString(a, b)
	want := strings.Index(a, b)
	if got != want {
		t.Fatalf("%s: IndexString(len(a)=%d, b=%q) = %d, want %d", tag, len(a), b, got, want)
	}
}

func TestIndexString(t *testing.T) {
	var maxLen = func() int { if runtime.GOARCH == "arm64" { return 32 }; return 63 }()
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
			checkIndexString(t, "pos", string(hay), string(needle))
			noMatch := append([]byte(nil), needle...)
			noMatch[blen-1] ^= 0x01
			checkIndexString(t, "no-match", string(hay), string(noMatch))
			if blen >= 3 {
				checkIndexString(t, "prefix", string(hay), string(needle[:blen-1]))
			}
		}
		// Equal-length haystack and needle (within the caller domain len(a) >= len(b)).
		eq := string(needle)
		checkIndexString(t, "equal-match", eq, string(needle))
		eqb := append([]byte(nil), needle...)
		eqb[blen-1] ^= 0x01
		checkIndexString(t, "equal-mismatch", string(eqb), string(needle))
		checkIndexString(t, "overlap", strings.Repeat("a", 50), strings.Repeat("a", blen))
		all := strings.Repeat("\xee", 40+blen)
		all = all[:7] + strings.Repeat("\x11", blen) + all[7+blen:]
		checkIndexString(t, "same-byte", all, strings.Repeat("\x11", blen))
		checkIndexString(t, "same-byte-absent", all, strings.Repeat("\x22", blen))
	}
	rng := rand.New(rand.NewSource(0x1dcf))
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
		checkIndexString(t, "random", string(a), string(needle))
	}
}

var sinkIndexString int

func BenchmarkIndexString(b *testing.B) {
	hay := strings.Repeat("the quick brown fox jumps over the lazy dog. ", 100)
	needle := "lazy"
	b.SetBytes(int64(len(hay)))
	b.ResetTimer()
	n := 0
	for i := 0; i < b.N; i++ {
		n = IndexString(hay, needle)
	}
	sinkIndexString = n
}
