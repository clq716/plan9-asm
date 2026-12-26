package curve25519

// freeze replaces the five 51-bit limbs at inout by those of the canonical
// representative of their value modulo 2^255-19 (all limbs below 2^51, value
// below p). Limbs may have up to 63 bits. Unlike the amd64 original it is also
// right for values from 2^255-2^51 to 2^255 other than p, see port.json.
//
//go:noescape
func freeze(inout *[5]uint64)
