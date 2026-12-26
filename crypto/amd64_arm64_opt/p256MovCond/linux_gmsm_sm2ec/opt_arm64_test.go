package sm2ec

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256MovCond/linux_gmsm_sm2ec/upstream"
)

type optFn = func(res, a, b *SM2P256Point, cond int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256MovCond)},
	{Name: "opt", Fn: p256MovCond},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 400 {
			res, a, b := check.Place[uint64](k, 12), check.Place[uint64](k/2, 12), check.Place[uint64](k/3, 12)
			switch k % 8 {
			case 5:
				res = a
			case 6:
				res = b
			case 7:
				a = b
			}
			check.FillEdge(rng, a)
			if k%8 != 7 {
				check.FillEdge(rng, b)
			}
			cond := k / 8 % 2
			want := append([]uint64(nil), b...)
			if cond != 0 {
				want = append([]uint64(nil), a...)
			}
			c := rec.Case(im.Name, fmt.Sprint("cond=", cond), a, b)
			im.Fn((*SM2P256Point)(unsafe.Pointer(&res[0])), (*SM2P256Point)(unsafe.Pointer(&a[0])), (*SM2P256Point)(unsafe.Pointer(&b[0])), cond)
			if d := check.Diff(res, want); d != "" {
				t.Fatalf("%s k=%d cond=%d: %s", im.Name, k, cond, d)
			}
			c.Out(res, a, b)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	// at 0 and at 8 modulo 16, as Go may place these types on the stack
	buf := make([]uint64, 512)
	for uintptr(unsafe.Pointer(&buf[0]))%64 != 0 {
		buf = buf[1:]
	}
	for off, name := range []string{"aligned", "8-mod-16"} {
		r, x, y := buf[off:][:12], buf[128+off:][:12], buf[256+off:][:12]
		check.Bench(b, impls, name, 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn((*SM2P256Point)(unsafe.Pointer(&r[0])), (*SM2P256Point)(unsafe.Pointer(&x[0])), (*SM2P256Point)(unsafe.Pointer(&y[0])), i&1)
			}
		})
		check.Bench(b, impls, name+" in place", 0, func(fn optFn, N int) { // t = t or y, as in the scalar multiplication
			for i := 0; i < N; i++ {
				fn((*SM2P256Point)(unsafe.Pointer(&r[0])), (*SM2P256Point)(unsafe.Pointer(&r[0])), (*SM2P256Point)(unsafe.Pointer(&y[0])), i&1)
			}
		})
	}
}
