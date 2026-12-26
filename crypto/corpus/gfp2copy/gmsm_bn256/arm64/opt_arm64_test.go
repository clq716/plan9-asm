package bn256

import (
	"testing"
	"unsafe"

	upstream "plan9asm/crypto/corpus/gfp2copy/gmsm_bn256/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(res, in *gfP2)

const words = int(unsafe.Sizeof(gfP2{}) / 8)

func flat(p *gfP2) []uint64 { return unsafe.Slice((*uint64)(unsafe.Pointer(p)), words) }

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGfp2Copy)},
	{Name: "opt", Fn: gfp2Copy},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 300 {
			res, in := check.New[gfP2](k), check.New[gfP2](k/2)
			if k%5 == 4 {
				res = in
			}
			check.Fill(rng, flat(in))
			want := append([]uint64(nil), flat(in)...)
			c := rec.Case(im.Name, "all", want)
			im.Fn(res, in)
			if d := check.Diff(flat(res), want); d != "" {
				t.Fatalf("%s k=%d: res %s", im.Name, k, d)
			}
			if d := check.Diff(flat(in), want); d != "" {
				t.Fatalf("%s k=%d: in %s", im.Name, k, d)
			}
			c.Out(flat(res))
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	// at 0 and at 8 modulo 16, as Go may place these types on the stack
	buf := make([]uint64, 3*(words+16)*4)
	for uintptr(unsafe.Pointer(&buf[0]))%64 != 0 {
		buf = buf[1:]
	}
	at := func(i, off int) *gfP2 { return (*gfP2)(unsafe.Pointer(&buf[i*(words+16)+off])) }
	for off, name := range []string{"aligned", "8-mod-16"} {
		x, y := at(0, off), at(1, off)
		check.Bench(b, impls, name, 8*words, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(x, y)
			}
		})
	}
	x, y := at(0, 0), at(1, 0)
	check.Bench(b, impls, "chained", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			flat(x)[0] = uint64(i)
			fn(y, x)
			fn(x, y)
		}
	})
}
