package hash_avx2

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: HashFNEON},
}

// On the small stack of a new goroutine the function has to grow it first.
func TestPortNewStack(t *testing.T) {
	var input [8192]byte
	golden.Fill(golden.NewRand(2), input[:])
	want, wantChain := refHashF(&input, 200, 5, 0, &refIV)
	for i := 0; i < 4; i++ {
		out, chain := new([64]uint32), new([8]uint32)
		done := make(chan bool)
		go func() {
			HashFNEON(&input, 200, 5, 0, &refIV, out, chain)
			done <- true
		}()
		<-done
		if *out != want || *chain != wantChain {
			t.Fatal("wrong result on a new stack")
		}
	}
}
