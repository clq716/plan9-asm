//go:build amd64

// Test of cswap(inout, v): the pointer argument addresses a [4][5]uint64
// array (160 bytes; the kernel frame comment says *[4][5]uint64 and the
// body reads all 160 bytes). With v == 1 the first two 5-word elements are
// exchanged with the last two in constant time, otherwise nothing changes.
package curve25519

import (
	"testing"
	"unsafe"
)

func TestCswap(t *testing.T) {
	var inout [4][5]uint64
	for e := 0; e < 4; e++ {
		for i := 0; i < 5; i++ {
			inout[e][i] = uint64(e*16 + i)
		}
	}
	a := append([]uint64(nil), inout[0][:]...)
	b := append([]uint64(nil), inout[1][:]...)
	c := append([]uint64(nil), inout[2][:]...)
	d := append([]uint64(nil), inout[3][:]...)
	cswap((*[5]uint64)(unsafe.Pointer(&inout[0])), 1)
	for i := 0; i < 5; i++ {
		if inout[0][i] != c[i] || inout[1][i] != d[i] || inout[2][i] != a[i] || inout[3][i] != b[i] {
			t.Fatalf("swap=1: elem mismatch at %d: %v %v %v %v", i, inout[0], inout[1], inout[2], inout[3])
		}
	}
	// v == 0 leaves everything untouched.
	cswap((*[5]uint64)(unsafe.Pointer(&inout[0])), 0)
	for i := 0; i < 5; i++ {
		if inout[0][i] != c[i] || inout[1][i] != d[i] || inout[2][i] != a[i] || inout[3][i] != b[i] {
			t.Fatal("swap=0 changed the elements")
		}
	}
}

func BenchmarkCswap(b *testing.B) {
	var inout [4][5]uint64
	p := (*[5]uint64)(unsafe.Pointer(&inout[0]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cswap(p, uint64(i&1))
	}
}
