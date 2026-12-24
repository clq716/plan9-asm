// Reference declarations extracted from the upstream Go files listed below.
package bls12377

import bits "math/bits"

// arithmetic_fallback.go:66
func reference(x, y *fe) {
	var carry uint64

	x[0], carry = bits.Add64(x[0], y[0], 0)
	x[1], carry = bits.Add64(x[1], y[1], carry)
	x[2], carry = bits.Add64(x[2], y[2], carry)
	x[3], carry = bits.Add64(x[3], y[3], carry)
	x[4], carry = bits.Add64(x[4], y[4], carry)
	x[5], _ = bits.Add64(x[5], y[5], carry)

	// if z > q --> z -= q
	// note: this is NOT constant time
	if !(x[5] < 0x01ae3a4617c510ea || (x[5] == 0x01ae3a4617c510ea && (x[4] < 0xc63b05c06ca1493b || (x[4] == 0xc63b05c06ca1493b && (x[3] < 0x1a22d9f300f5138f || (x[3] == 0x1a22d9f300f5138f && (x[2] < 0x1ef3622fba094800 || (x[2] == 0x1ef3622fba094800 && (x[1] < 0x170b5d4430000000 || (x[1] == 0x170b5d4430000000 && (x[0] < 0x8508c00000000001))))))))))) {
		var b uint64
		x[0], b = bits.Sub64(x[0], 0x8508c00000000001, 0)
		x[1], b = bits.Sub64(x[1], 0x170b5d4430000000, b)
		x[2], b = bits.Sub64(x[2], 0x1ef3622fba094800, b)
		x[3], b = bits.Sub64(x[3], 0x1a22d9f300f5138f, b)
		x[4], b = bits.Sub64(x[4], 0xc63b05c06ca1493b, b)
		x[5], _ = bits.Sub64(x[5], 0x01ae3a4617c510ea, b)
	}
}

// field_element.go:12
type fe /***			***/ [6]uint64
