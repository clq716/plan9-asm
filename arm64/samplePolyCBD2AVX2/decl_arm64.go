package mlkem

const n = 256 // coefficients per polynomial

type fieldElement uint16

type ringElement [n]fieldElement

// samplePolyCBD2NEON sets f to the 256 coefficients that SamplePolyCBD of
// FIPS 203 (Algorithm 8, eta = 2) derives from the 128 random bytes in buf.
// Coefficient i is the sum of bits 4i..4i+1 minus the sum of bits
// 4i+2..4i+3, reduced to [0, 3329). f and buf must not overlap. The time
// does not depend on the data.
//
//go:noescape
func samplePolyCBD2NEON(f *ringElement, buf *[128]byte)
