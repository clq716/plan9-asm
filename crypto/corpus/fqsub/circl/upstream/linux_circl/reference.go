// Reference declarations extracted from the upstream Go files listed below.
package fourq

import binary "encoding/binary"
import bits "math/bits"

// fq.go:11
type Fq [2]Fp

// fq_noasm.go:13
func reference(c, a, b *Fq) { fqSubGeneric(c, a, b) }

// fp.go:10
var modulusP = Fp{
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f,
}

// fp.go:19
type Fp [SizeFp]byte

// fq_generic.go:8
func fqSubGeneric(c, a, b *Fq) {
	fpSubGeneric(&c[0], &a[0], &b[0])
	fpSubGeneric(&c[1], &a[1], &b[1])
}

// fp.go:16
const SizeFp = 16

// fp_generic.go:30
func fpSubGeneric(c, a, b *Fp) {
	a0 := binary.LittleEndian.Uint64(a[0*8 : 1*8])
	a1 := binary.LittleEndian.Uint64(a[1*8 : 2*8])

	b0 := binary.LittleEndian.Uint64(b[0*8 : 1*8])
	b1 := binary.LittleEndian.Uint64(b[1*8 : 2*8])

	c0, x := bits.Sub64(a0, b0, 0)
	c1, _ := bits.Sub64(a1, b1, x)
	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Sub64(c0, 0, x)
	c1, _ = bits.Sub64(c1>>1, 0, x)

	binary.LittleEndian.PutUint64(c[0*8:1*8], c0)
	binary.LittleEndian.PutUint64(c[1*8:2*8], c1)
}
