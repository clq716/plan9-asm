package curve25519

import (
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: freeze}}

// TestPortAmd64Range checks the inputs left out of the recording, on which the
// amd64 original is wrong: values from 2^255-2^51 to 2^255 in many
// representations.
func TestPortAmd64Range(t *testing.T) {
	rng := golden.NewRand(4)
	base := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), new(big.Int).Lsh(big.NewInt(1), 51))
	seen := 0
	for i := 0; i < 600; i++ {
		v := new(big.Int).Add(base, big.NewInt(rng.Int64N(1<<51)))
		if i%3 == 0 {
			v.Sub(portPrime, big.NewInt(rng.Int64N(40)-20))
		}
		x := portLimbs(rng, v, 51+rng.IntN(12))
		if portAmd64Wrong(x) {
			seen++
		}
		got := x
		freeze(&got)
		if want := refFreeze(x); got != want {
			t.Fatalf("%x: got %x want %x", x, got, want)
		}
	}
	if seen < 100 {
		t.Fatalf("only %d inputs from the range where amd64 is wrong", seen)
	}
}
