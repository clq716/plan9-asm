//go:build plan9_record

package curve25519

import (
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: freeze},
}

// portAmd64Model is what the amd64 original computes: the three carry passes,
// then p is subtracted when limbs 1-4 are all 2^51-1 and limb 0 is at most
// 2^51-19 (CMPQ R10,SI with CMOVQLT clears the flag when 2^51-19 < limb 0).
func portAmd64Model(x [5]uint64) [5]uint64 {
	y := portPasses(x)
	if y[1]&y[2]&y[3]&y[4] == refMask && int64(refMask-18) >= int64(y[0]) {
		y[0] -= refMask - 18
		for i := 1; i < 5; i++ {
			y[i] -= refMask
		}
	}
	return y
}

// TestPortAmd64Defect shows the defect of the original that the port does not
// reproduce: between 2^255-2^51 and 2^255 only p itself is reduced correctly.
func TestPortAmd64Defect(t *testing.T) {
	for _, d := range []int64{0, -1, -2, -1000, -(1 << 40), 1, 5, 18} {
		v := new(big.Int).Add(portPrime, big.NewInt(d))
		x := portSplit(v)
		got := x
		freeze(&got)
		if got != portAmd64Model(x) {
			t.Errorf("p%+d: amd64 gives %x, the model of its defect %x", d, got, portAmd64Model(x))
		}
		if (got == refFreeze(x)) != (d == 0) || portAmd64Wrong(x) != (d != 0) {
			t.Errorf("p%+d: amd64 gives %x, the right result is %x", d, got, refFreeze(x))
		}
	}
}
