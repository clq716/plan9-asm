// Adapted from cloudflare/go/src/src/crypto/internal/edwards25519/field/fe_test.go.
package field

import (
	"math/rand"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	sample := func() Element {
		limb := func() uint64 { return rng.Uint64() & ((1 << 52) - 1) }
		return Element{limb(), limb(), limb(), limb(), limb()}
	}
	for i := 0; i < 1024; i++ {
		got := sample()
		if i == 0 {
			got = Element{}
		}
		want := got
		y := sample()
		refY := y
		feMulGeneric(&want, &want, &refY)
		feMul(&got, &got, &y)
		if got != want || y != refY || (got.l0|got.l1|got.l2|got.l3|got.l4)>>52 != 0 {
			t.Fatalf("case %d, got %#v, want %#v", i, got, want)
		}
	}
}
func Measure(b *testing.B) {
	x := Element{1, 2, 3, 4, 5}
	y := Element{6, 7, 8, 9, 10}
	var out Element
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		feMul(&out, &x, &y)
	}
}
