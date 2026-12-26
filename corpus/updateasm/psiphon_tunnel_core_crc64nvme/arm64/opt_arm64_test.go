package crc64nvme

import (
	"fmt"
	"hash/crc64"
	"math/bits"
	"testing"

	"plan9asm/internal/check"
	upstream "plan9asm/corpus/updateasm/psiphon_tunnel_core_crc64nvme/arm64/upstream"
)

type optFn = func(crc uint64, p []byte) (checksum uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "pmull sha3", Fn: check.Cast[optFn](upstream.OfficialUpdateAsm)},
	{Name: "opt", Need: "pmull", Fn: updateAsm},
}

// CRC-64/NVME, reflected; updateAsm folds only whole 128-byte blocks.
var nvme = crc64.MakeTable(bits.Reverse64(0xad93d23594c93659))

func TestOpt(t *testing.T) {
	if got := crc64.Checksum([]byte("123456789"), nvme); got != 0xae8b14860a799888 {
		t.Fatalf("reference table: check value %x", got)
	}
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		k := 0
		for _, n := range check.Lens(270, 383, 384, 385, 512, 1000, 1024, 1153, 2048, 4096, 4224) {
			k++
			p := check.Place[byte](k, n)
			check.Fill(rng, p)
			crc := rng.Uint64()
			switch k % 5 {
			case 1:
				crc = 0
			case 2:
				crc = ^uint64(0)
			case 3:
				for i := range p {
					p[i] = 0xff
				}
			}
			want := crc64.Update(crc, nvme, p[:n&^127])
			c := rec.Case(im.Name, fmt.Sprint("blocks", min(n/128, 9)), crc, p)
			got := im.Fn(crc, p)
			if got != want {
				t.Fatalf("%s n=%d crc=%x: %x want %x", im.Name, n, crc, got, want)
			}
			c.Out(got)
		}
	})
}

var sink uint64

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{256, 1024, 4096, 16384} {
		p := check.New[[16384]byte](0)[:n]
		check.Fill(check.NewRand(2), p)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			crc := uint64(0x123456789abcdef0)
			for i := 0; i < N; i++ {
				crc = fn(crc, p)
			}
			sink = crc
		})
	}
}
