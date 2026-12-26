package mlkem

const n = 256 // coefficients per polynomial

type fieldElement uint16

type ringElement [n]fieldElement

// samplePolyCBD3NEON sets f to the 256 coefficients that SamplePolyCBD of
// FIPS 203 (Algorithm 8, eta = 3) derives from the 192 random bytes in buf.
// Coefficient i is the sum of bits 6i..6i+2 minus the sum of bits
// 6i+3..6i+5, reduced to [0, 3329). f and buf must not overlap. The time
// does not depend on the data.
//
//go:noescape
func samplePolyCBD3NEON(f *ringElement, buf *[192]byte)
