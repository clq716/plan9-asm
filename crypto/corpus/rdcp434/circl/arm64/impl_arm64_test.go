package p434

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: rdcP434},
}

// Not promised by amd64: x keeps its value, and z may be the lower or upper half of x.
func TestPortInput(t *testing.T) {
	rng := golden.NewRand(2)
	for i := 0; i < 50; i++ {
		w := portRand(rng, 14, i%2 == 1)
		x := portCopy(i, w)
		want := golden.Place[uint64](i, 7)
		rdcP434(portArr[Fp](want), portArr[FpX2](x))
		if d := golden.Diff(x, w); d != "" {
			t.Fatal("x changed: ", d)
		}
		for off := 0; off <= 7; off++ {
			x = portCopy(i, w)
			rdcP434(portArr[Fp](x[off:]), portArr[FpX2](x))
			if d := golden.Diff(x[off:off+7], want); d != "" {
				t.Fatalf("z = &x[%d]: %s", off, d)
			}
		}
	}
}
