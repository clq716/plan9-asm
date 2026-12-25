package bytealg

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/IndexString/linux_biscuit/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(a, b string) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialIndexString)},
	{Name: "opt", Need: "sve", Fn: IndexString},
}

const (
	maxLen     = 8     // longest b the package passes
	aMayBeLess = false // len(a) < len(b) is not allowed
)

// str returns a string that shares the memory of b
func str(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func ref(a, b []byte) int {
	for i := 0; i+len(b) <= len(a); i++ {
		if string(a[i:i+len(b)]) == string(b) {
			return i
		}
	}
	return -1
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(a, b []byte) {
			r := rec.Case(im.Name, fmt.Sprint("k", len(b)), a, b)
			got := im.Fn(str(a), str(b))
			if want := ref(a, b); got != want {
				t.Fatalf("%s Index(%q, %q): got %d want %d", im.Name, a, b, got, want)
			}
			r.Out(got)
		}
		for k := 2; k <= maxLen; k++ {
			for _, n := range check.Lens(70, 95, 96, 97, 127, 128, 129, 130, 200) {
				if n < k && !aMayBeLess {
					continue
				}
				if n > 40 && k > 9 && rng.IntN(3) != 0 {
					continue
				}
				a, b := check.Place[byte](rng.IntN(2), n), check.Place[byte](rng.IntN(2), k)
				if rng.IntN(4) == 0 {
					a = check.Off[byte](rng.IntN(64), n)
				}
				// two letters: many positions agree in some of the bytes
				rare := 1 + rng.IntN(12)
				for i := range b {
					b[i] = 'a' + byte(min(1, rng.IntN(rare)))
				}
				for i := range a {
					a[i] = 'a' + byte(min(1, rng.IntN(rare)))
				}
				one(a, b)
				if n < k {
					continue
				}
				copy(a[rng.IntN(n-k+1):], b)
				one(a, b)
				copy(a[n-k:], b)
				one(a, b)
				// exactly one match in other bytes, everything else differs in one byte
				for i := range a {
					a[i] = 0xc3
				}
				i := rng.IntN(n - k + 1)
				copy(a[i:], b)
				one(a, b)
				a[i+rng.IntN(k)] ^= 1 << rng.IntN(8)
				one(a, b)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, bytes int, x, y []byte) {
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {
			x, y := str(x), str(y)
			for i := 0; i < N; i++ {
				fn(x, y)
			}
		})
	}
	needle := []byte("tion of the first match in a row")
	for _, k := range []int{2, 4, 7, 8, 16, 32} {
		if k > maxLen {
			break
		}
		sep := needle[:k]
		if k <= 8 { // bytes.Index calls the function directly up to 16 bytes
			run(fmt.Sprintf("k=%d/none/n=16", k), 16, []byte("a sieve can sort")[:16], sep)
			run(fmt.Sprintf("k=%d/at=8/n=16", k), 8, append([]byte("no func "), needle[:8]...), sep)
		}
		for _, p := range []int{0, 30, 200, 1000} {
			x := bytes.Repeat([]byte("the rest is written to stdout; "), 40)[:1100]
			copy(x[p:], sep)
			run(fmt.Sprintf("k=%d/at=%d", k, p), p+k, x, sep)
		}
	}
	// the first and the last byte are equal at every position
	run("worst case/n=1024", 1024, bytes.Repeat([]byte{'a'}, 1024), []byte("aaabaaaa"))

	// a text where the first letter is frequent
	words := bytes.Fields([]byte("the of and to in is that for it as was with be by on not this but are from they which you or had we an were there been their one has all would will what about time than into only some could them other then its more two may first any these like now out over such our man even most made after also did many off before must through"))
	rng := check.NewRand(7)
	var text []byte
	for len(text) < 2000 {
		text = append(append(text, words[rng.IntN(len(words))]...), ' ')
	}
	for _, sep := range []string{"tr", "tion", "thread", "ten thousand more", "the function returns the first m"} {
		if len(sep) > maxLen {
			break
		}
		run(fmt.Sprintf("text/k=%d", len(sep)), 2000, text[:2000], []byte(sep))
	}

	// short words of different lengths, as in strings.Index(field, sep)
	words = make([][]byte, 256)
	for i := range words {
		w := make([]byte, 5+rng.IntN(12))
		for j := range w {
			w[j] = "abcdefgh=:, "[rng.IntN(12)]
		}
		words[i] = w
	}
	strs := make([]string, 256)
	for i, w := range words {
		strs[i] = string(w)
	}
	for _, sep := range []string{", ", "=abc"} {
		check.Bench(b, impls, fmt.Sprintf("words/k=%d", len(sep)), 10, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(strs[i%256], sep)
			}
		})
	}
}
