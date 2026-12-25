package algo

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/lastIndexByteTwo/upstream"
)

type optFn = func(s []byte, b1, b2 byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialLastIndexByteTwo)},
	{Name: "opt", Need: "sve", Fn: lastIndexByteTwo},
}

func ref(s []byte, b1, b2 byte) int {
	i := len(s) - 1
	for i >= 0 && s[i] != b1 && s[i] != b2 {
		i--
	}
	return i
}

// pairs are the two cases of a letter, equal bytes, neighbours and extremes.
var pairs = [][2]byte{{'a', 'A'}, {'Z', 'z'}, {'x', 'x'}, {'a', 'b'}, {0, 255}, {255, 0}, {0, 254}, {1, 255}, {0, 0}, {255, 255}, {127, 128}, {128, 126}, {0, 128}, {7, 200}}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(s []byte, b1, b2 byte) {
			r := rec.Case(im.Name, fmt.Sprint("n", len(s)/8*8), s, b1, b2)
			got := im.Fn(s, b1, b2)
			if want := ref(s, b1, b2); got != want {
				t.Fatalf("%s n=%d b1=%d b2=%d: got %d want %d", im.Name, len(s), b1, b2, got, want)
			}
			r.Out(got)
		}
		fill := func(s []byte, b1, b2 byte) { // anything but the two needles
			for i := range s {
				for s[i] = byte(rng.Uint32()); s[i] == b1 || s[i] == b2; {
					s[i]++
				}
			}
		}
		for _, n := range check.Lens(330, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 4; k++ {
				s := check.Place[byte](k, n)
				if k > 1 {
					s = check.Off[byte](rng.IntN(64), n) // guard bytes are next to the buffer
					fill(s, 0xc3, 0xc3)
					one(s, 0xc3, 0xc3)
				}
				p := pairs[rng.IntN(len(pairs))]
				if rng.IntN(3) == 0 {
					p = [2]byte{byte(rng.Uint32()), byte(rng.Uint32())}
				}
				fill(s, p[0], p[1])
				one(s, p[0], p[1])
				if n == 0 {
					continue
				}
				i := rng.IntN(n)
				s[i] = p[rng.IntN(2)]
				one(s, p[0], p[1]) // one match
				for j := i - 1; j >= 0; j -= 1 + rng.IntN(9) {
					s[j] = p[rng.IntN(2)]
				}
				one(s, p[0], p[1]) // the last of several
				s[n-1] = p[rng.IntN(2)]
				one(s, p[0], p[1])
			}
		}
		// every byte value against every kind of pair
		all := check.Buf[byte](256)
		for i := range all {
			all[i] = byte(i)
		}
		for _, p := range pairs {
			for from := 0; from < 256; from += 1 + rng.IntN(3) {
				one(all[:256-from], p[0], p[1])
				one(all[from:min(from+1+rng.IntN(32), 256)], p[0], p[1])
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, bytes, pos int, s []byte, b1, b2 byte) {
		for i := range s {
			s[i] = 'x'
		}
		if pos >= 0 {
			s[len(s)-1-pos] = b2
		}
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(s, b1, b2)
			}
		})
	}
	for _, n := range []int{0, 5, 16, 32, 64, 100, 1024, 65536} {
		run(fmt.Sprint("none/n=", n), n, -1, check.Off[byte](0, n), 'a', 'A')
	}
	for _, p := range []int{0, 5, 20, 40, 100, 200, 1023} {
		run(fmt.Sprint("at=", p), p+1, p, check.Off[byte](0, 1024), 'a', 'A')
	}
	run("unaligned/at=100", 101, 100, check.Off[byte](7, 1024), 'a', 'A')
	run("unaligned/at=1000", 1001, 1000, check.Off[byte](7, 1024), 'a', 'A')
	run("other pair/none/n=16", 16, -1, check.Off[byte](0, 16), 'a', 'B')
	run("other pair/none/n=65536", 65536, -1, check.Off[byte](0, 65536), 'a', 'B')
	run("other pair/at=5", 6, 5, check.Off[byte](0, 1024), 'a', 'B')
	run("other pair/at=100", 101, 100, check.Off[byte](0, 1024), 'a', 'B')
	run("other pair/at=1023", 1024, 1023, check.Off[byte](0, 1024), 'a', 'B')

	// fzf: the letters of a pattern in many short lines, each search ends before the last match
	rng := check.NewRand(3)
	const text = "src/github.com/junegunn/fzf/internal/Algorithm/IndexByteTwo_Arm64_Test.go"
	lines := make([][]byte, 64)
	for i := range lines {
		lines[i] = []byte(text[rng.IntN(30):])
	}
	check.Bench(b, impls, "fzf", 12, func(fn optFn, N int) {
		line, k := lines[0], 0
		for i := 0; i < N; i++ {
			c := "tsetog"[k]
			p := fn(line, c, c-32)
			if k++; p < 0 || k == 6 {
				k, line = 0, lines[i%64]
			} else {
				line = line[:p]
			}
		}
	})
}
