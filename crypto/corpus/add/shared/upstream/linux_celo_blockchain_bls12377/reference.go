// Reference declarations extracted from the upstream Go files listed below.
package bls12377

import bits "math/bits"

// arithmetic_fallback.go:43
func reference(z, x, y *fe) {
	var carry uint64

	z[0], carry = bits.Add64(x[0], y[0], 0)
	z[1], carry = bits.Add64(x[1], y[1], carry)
	z[2], carry = bits.Add64(x[2], y[2], carry)
	z[3], carry = bits.Add64(x[3], y[3], carry)
	z[4], carry = bits.Add64(x[4], y[4], carry)
	z[5], _ = bits.Add64(x[5], y[5], carry)

	// if z > q --> z -= q
	// note: this is NOT constant time
	if !(z[5] < 0x01ae3a4617c510ea || (z[5] == 0x01ae3a4617c510ea && (z[4] < 0xc63b05c06ca1493b || (z[4] == 0xc63b05c06ca1493b && (z[3] < 0x1a22d9f300f5138f || (z[3] == 0x1a22d9f300f5138f && (z[2] < 0x1ef3622fba094800 || (z[2] == 0x1ef3622fba094800 && (z[1] < 0x170b5d4430000000 || (z[1] == 0x170b5d4430000000 && (z[0] < 0x8508c00000000001))))))))))) {
		var b uint64
		z[0], b = bits.Sub64(z[0], 0x8508c00000000001, 0)
		z[1], b = bits.Sub64(z[1], 0x170b5d4430000000, b)
		z[2], b = bits.Sub64(z[2], 0x1ef3622fba094800, b)
		z[3], b = bits.Sub64(z[3], 0x1a22d9f300f5138f, b)
		z[4], b = bits.Sub64(z[4], 0xc63b05c06ca1493b, b)
		z[5], _ = bits.Sub64(z[5], 0x01ae3a4617c510ea, b)
	}
}

// field_element.go:12
type fe /***			***/ [6]uint64
