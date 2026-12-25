package hexutil

import (
	"encoding/hex"
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/encodeBlocks/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst, src *byte, blocks int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEncodeBlocks)},
	{Name: "opt", Fn: encodeBlocks},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(40, 63, 64, 65, 255) {
			if n == 0 { // the original loop runs at least once
				continue
			}
			for k := range 4 {
				src, dst := check.Place[byte](k, 16*n), check.Place[byte](k/2, 32*n)
				check.Fill(rng, src)
				if k == 0 {
					for i := range src {
						src[i] = byte(i + n)
					}
				}
				want := []byte(hex.EncodeToString(src))
				r := rec.Case(im.Name, "encode", src)
				im.Fn(&dst[0], &src[0], n)
				r.Out(dst)
				if d := check.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d: %s", im.Name, n, d)
				}
			}
			// in place: the input is the second half of the output
			buf := check.Place[byte](0, 32*n)
			src := buf[16*n:]
			check.Fill(rng, buf)
			want := []byte(hex.EncodeToString(src))
			r := rec.Case(im.Name, "in place", src)
			im.Fn(&buf[0], &src[0], n)
			r.Out(buf)
			if d := check.Diff(buf, want); d != "" {
				t.Fatalf("%s in place n=%d: %s", im.Name, n, d)
			}
		}
	})
}

// The stack check has to work: at some depth the stack of a new goroutine grows
// inside the call.
func TestGrow(t *testing.T) {
	check.Each(t, impls, func(im check.Impl[optFn]) {
		src, dst := make([]byte, 48), make([]byte, 96)
		check.Fill(check.NewRand(1), src)
		want := hex.EncodeToString(src)
		done := make(chan int)
		go func() { done <- down(im.Fn, dst, src, want, 400) }()
		if bad := <-done; bad != 0 {
			t.Fatalf("%s: %d wrong results", im.Name, bad)
		}
	})
}

//go:noinline
func down(fn optFn, dst, src []byte, want string, depth int) (bad int) {
	clear(dst)
	fn(&dst[0], &src[0], 3)
	if string(dst) != want {
		bad = 1
	}
	if depth > 0 {
		bad += down(fn, dst, src, want, depth-1)
	}
	return bad
}

func BenchmarkOpt(b *testing.B) {
	src, dst := check.Off[byte](0, 1<<16), check.Off[byte](0, 1<<17)
	check.Fill(check.NewRand(1), src)
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 16, 64, 256, 4096} { // 16 bytes each
		check.Bench(b, impls, fmt.Sprintf("%dB", 16*n), 16*n, func(fn optFn, N int) {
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
			sum += 16 * ns[i]
		}
		check.Bench(b, impls, fmt.Sprintf("random 16-%dB", 16*m), sum/len(ns), func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				k := i % 16384
				fn(&dst[2*off[k]], &src[off[k]], ns[k])
			}
		})
	}
}
