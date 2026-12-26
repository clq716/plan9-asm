// Reference declarations extracted from the upstream Go files listed below.
package fourq

import binary "encoding/binary"
import bits "math/bits"

// fq.go:11
type Fq [2]Fp

// fq_noasm.go:15
func reference(c, a *Fq) { fqSqrGeneric(c, a) }

// fp.go:10
var modulusP = Fp{
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f,
}

// fp.go:19
type Fp [SizeFp]byte

// fq_generic.go:23
func fqSqrGeneric(c, a *Fq) {
	var aa0, a01, aa1 Fp
	fpSqrGeneric(&aa0, &a[0])
	fpMulGeneric(&a01, &a[0], &a[1])
	fpSqrGeneric(&aa1, &a[1])
	fpSubGeneric(&c[0], &aa0, &aa1)
	fpAddGeneric(&c[1], &a01, &a01)
}

// fp.go:16
const SizeFp = 16

// fp_generic.go:85
func fpSqrGeneric(c, a *Fp) { fpMulGeneric(c, a, a) }

// fp_generic.go:47
func fpMulGeneric(c, a, b *Fp) {
	a0 := binary.LittleEndian.Uint64(a[0*8 : 1*8])
	a1 := binary.LittleEndian.Uint64(a[1*8 : 2*8])

	b0 := binary.LittleEndian.Uint64(b[0*8 : 1*8])
	b1 := binary.LittleEndian.Uint64(b[1*8 : 2*8])

	c1, c0 := bits.Mul64(a0, b0)
	hi, lo := bits.Mul64(a0, b1)
	c0, x := bits.Add64(c0, hi<<1, 0)
	c1, x = bits.Add64(c1, lo, x)
	c2, _ := bits.Add64(0, 0, x)

	hi, lo = bits.Mul64(a1, b0)
	c0, x = bits.Add64(c0, hi<<1, 0)
	c1, x = bits.Add64(c1, lo, x)
	c2, _ = bits.Add64(c2, 0, x)

	hi, lo = bits.Mul64(a1, b1)
	lo, x = bits.Add64(lo, lo, 0)
	hi, _ = bits.Add64(hi, hi, x)

	c0, x = bits.Add64(c0, lo, 0)
	c1, x = bits.Add64(c1, hi, x)
	c2, _ = bits.Add64(c2, 0, x)

	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, c2<<1, x)
	c1, _ = bits.Add64(c1>>1, 0, x)

	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, 0, x)
	c1, _ = bits.Add64(c1>>1, 0, x)

	binary.LittleEndian.PutUint64(c[0*8:1*8], c0)
	binary.LittleEndian.PutUint64(c[1*8:2*8], c1)
}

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

// fp_generic.go:13
func fpAddGeneric(c, a, b *Fp) {
	a0 := binary.LittleEndian.Uint64(a[0*8 : 1*8])
	a1 := binary.LittleEndian.Uint64(a[1*8 : 2*8])

	b0 := binary.LittleEndian.Uint64(b[0*8 : 1*8])
	b1 := binary.LittleEndian.Uint64(b[1*8 : 2*8])

	c0, x := bits.Add64(a0, b0, 0)
	c1, _ := bits.Add64(a1, b1, x)
	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, 0, x)
	c1, _ = bits.Add64(c1>>1, 0, x)

	binary.LittleEndian.PutUint64(c[0*8:1*8], c0)
	binary.LittleEndian.PutUint64(c[1*8:2*8], c1)
}
