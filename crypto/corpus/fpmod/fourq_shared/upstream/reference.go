// Reference declarations extracted from the upstream Go files listed below.
package fourq

import binary "encoding/binary"
import bits "math/bits"

// fp.go:19
type Fp [SizeFp]byte

// fp_noasm.go:6
func reference(c *Fp) { fpModGeneric(c) }

// fp.go:10
var modulusP = Fp{
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f,
}

// fp.go:16
const SizeFp = 16

// fp_generic.go:11
func fpModGeneric(c *Fp) { fpSubGeneric(c, c, &modulusP) }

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
