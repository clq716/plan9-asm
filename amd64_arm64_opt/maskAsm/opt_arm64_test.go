package websocket

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/maskAsm/upstream"
)

type optFn = func(b *byte, len int, key uint32) uint32

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMaskAsm)},
	{Name: "opt", Need: "sve", Fn: maskAsm},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(330, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 8; k++ {
				var b []byte
				if k < 2 {
					b = check.Place[byte](k, n)
				} else {
					b = check.Off[byte](rng.IntN(64), n)
				}
				check.Fill(rng, b)
				key := rng.Uint32()
				var k4 [4]byte
				binary.LittleEndian.PutUint32(k4[:], key)
				want := make([]byte, n)
				for i := range want {
					want[i] = b[i] ^ k4[i%4]
				}
				var p *byte
				if n > 0 {
					p = &b[0]
				}
				r := rec.Case(im.Name, fmt.Sprint("n", n/8*8), b, key)
				got := im.Fn(p, n, key)
				if d := check.Diff(b, want); d != "" {
					t.Fatalf("%s n=%d: %s", im.Name, n, d)
				}
				if next := key>>(8*(n%4)) | key<<(32-8*(n%4)); got != next {
					t.Fatalf("%s n=%d: next key %#x want %#x", im.Name, n, got, next)
				}
				r.Out(b, got)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	// Every message is masked once, so the short ones rotate through 64 buffers.
	run := func(label string, off, n int) {
		step := (off + n + 127) &^ 63
		x := check.Off[byte](off, 64*step)
		check.Bench(b, impls, label, n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				if n > 256 {
					fn(&x[0], n, 0x12345678)
				} else {
					fn(&x[i%64*step], n, 0x12345678)
				}
			}
		})
	}
	for _, n := range []int{8, 16, 31, 64, 125, 200, 512, 1024, 4096, 65536} {
		run(fmt.Sprint("n=", n), 0, n)
	}
	// the payload follows a header of 6, 8 or 14 bytes
	run("header 6/n=31", 6, 31)
	run("header 6/n=125", 6, 125)
	run("header 8/n=200", 8, 200)
	run("header 8/n=512", 8, 512)
	run("header 8/n=4096", 8, 4096)
	run("header 14/n=65536", 14, 65536)
	for _, m := range []int{16, 64, 256} {
		rng := check.NewRand(3)
		lens := make([]int, 16384)
		for i := range lens {
			lens[i] = 1 + rng.IntN(m)
		}
		x := check.Off[byte](8, m)
		check.Bench(b, impls, fmt.Sprint("n=1..", m), m/2, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&x[0], lens[i%16384], 0x12345678)
			}
		})
	}
}
