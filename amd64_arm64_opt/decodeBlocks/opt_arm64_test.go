package hexutil

import (
	"encoding/hex"
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/decodeBlocks/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst, src *byte, blocks int) (chars int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDecodeBlocks)},
	{Name: "opt", Fn: decodeBlocks},
}

const digits = "0123456789abcdef0123456789ABCDEF"

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		// decode src and compare with encoding/hex; the bytes behind the last valid block stay as they were
		one := func(group string, dst, src []byte) {
			n, good := len(src)/32, 0
			for good < n {
				ok := true
				for _, c := range src[32*good:][:32] {
					ok = ok && isHex(c)
				}
				if !ok {
					break
				}
				good++
			}
			want := append([]byte(nil), dst...)
			hex.Decode(want, append([]byte(nil), src[:32*good]...))
			r := rec.Case(im.Name, group, src, dst)
			got := im.Fn(&dst[0], &src[0], n)
			r.Out(got, dst)
			if got != 32*good {
				t.Fatalf("%s %s: %d blocks, %d valid: result %d", im.Name, group, n, good, got)
			}
			if d := check.Diff(dst, want); d != "" {
				t.Fatalf("%s %s: %d blocks, %d valid: %s", im.Name, group, n, good, d)
			}
		}
		fill := func(p []byte) {
			for i := range p {
				p[i] = digits[rng.IntN(32)]
			}
		}
		for _, n := range check.Lens(33, 63, 64, 65, 128) {
			if n == 0 { // the original loop runs at least once
				continue
			}
			for k := range 4 {
				src, dst := check.Place[byte](k, 32*n), check.Place[byte](k/2, 16*n)
				fill(src)
				one("valid", dst, src)
				// in place, and with several blocks that are not valid
				buf := check.Off[byte](rng.IntN(16), 32*n)
				fill(buf)
				if k%2 == 1 {
					for range 1 + rng.IntN(3) {
						buf[rng.IntN(len(buf))] = byte(rng.Uint32())
					}
				}
				src = append([]byte(nil), buf...)
				want := append([]byte(nil), buf...)
				ref := im.Fn(&dst[0], &src[0], n)
				copy(want, dst[:ref/2])
				r := rec.Case(im.Name, "in place", buf)
				got := im.Fn(&buf[0], &buf[0], n)
				r.Out(got, buf)
				if d := check.Diff(buf, want); d != "" || got != ref {
					t.Fatalf("%s in place n=%d: %d want %d, %s", im.Name, n, got, ref, d)
				}
			}
		}
		// every character that is not a digit, at every position
		for c := range 256 {
			for n := 1; n <= 9; n++ {
				src, dst := check.Place[byte](c+n, 32*n), check.Place[byte](c, 16*n)
				fill(src)
				src[(c*7+n*13+rng.IntN(32*n))%len(src)] = byte(c)
				one("character", dst, src)
			}
		}
		for i := range 9 * 32 {
			for _, c := range []byte{'g', '/', ':', '@', 'G', '`', 0, 255, 0xb0} {
				src, dst := check.Place[byte](i, 9*32), check.Place[byte](i/2, 9*16)
				fill(src)
				src[i] = c
				one("position", dst, src)
			}
		}
	})
}

// The stack check has to work: at some depth the stack of a new goroutine grows
// inside the call.
func TestGrow(t *testing.T) {
	check.Each(t, impls, func(im check.Impl[optFn]) {
		want, dst := make([]byte, 48), make([]byte, 48)
		check.Fill(check.NewRand(1), want)
		src := []byte(hex.EncodeToString(want))
		done := make(chan int)
		go func() { done <- down(im.Fn, dst, src, want, 400) }()
		if bad := <-done; bad != 0 {
			t.Fatalf("%s: %d wrong results", im.Name, bad)
		}
	})
}

//go:noinline
func down(fn optFn, dst, src, want []byte, depth int) (bad int) {
	clear(dst)
	if n := fn(&dst[0], &src[0], 3); n != 96 || string(dst) != string(want) {
		bad = 1
	}
	if depth > 0 {
		bad += down(fn, dst, src, want, depth-1)
	}
	return bad
}

func BenchmarkOpt(b *testing.B) {
	raw := make([]byte, 1<<16)
	check.Fill(check.NewRand(1), raw)
	src, dst := check.Off[byte](0, 1<<17), check.Off[byte](0, 1<<16)
	hex.Encode(src, raw)
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 16, 64, 256, 2048} { // 32 characters each
		check.Bench(b, impls, fmt.Sprintf("%d chars", 32*n), 32*n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], &src[0], n)
			}
		})
	}
	// addresses and hashes mixed, and data of 1 to 16 blocks, at any address
	for _, m := range []int{2, 16} {
		rng := check.NewRand(2)
		var ns, off [16384]int
		sum := 0
		for i := range ns {
			ns[i], off[i] = 1+rng.IntN(m), rng.IntN(1024)
			sum += 32 * ns[i]
		}
		check.Bench(b, impls, fmt.Sprintf("random 32-%d", 32*m), sum/len(ns), func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				k := i % 16384
				fn(&dst[off[k]], &src[2*off[k]], ns[k])
			}
		})
	}
}
