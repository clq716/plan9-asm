// Reference declarations extracted from the upstream Go files listed below.
package bls12377

import bits "math/bits"

// field_element.go:12
type fe /***			***/ [6]uint64

// arithmetic_fallback.go:145
func reference(z, x, y *fe) {
	var b uint64
	z[0], b = bits.Sub64(x[0], y[0], 0)
	z[1], b = bits.Sub64(x[1], y[1], b)
	z[2], b = bits.Sub64(x[2], y[2], b)
	z[3], b = bits.Sub64(x[3], y[3], b)
	z[4], b = bits.Sub64(x[4], y[4], b)
	z[5], b = bits.Sub64(x[5], y[5], b)
	if b != 0 {
		var c uint64
		z[0], c = bits.Add64(z[0], 0x8508c00000000001, 0)
		z[1], c = bits.Add64(z[1], 0x170b5d4430000000, c)
		z[2], c = bits.Add64(z[2], 0x1ef3622fba094800, c)
		z[3], c = bits.Add64(z[3], 0x1a22d9f300f5138f, c)
		z[4], c = bits.Add64(z[4], 0xc63b05c06ca1493b, c)
		z[5], _ = bits.Add64(z[5], 0x01ae3a4617c510ea, c)
	}
}
