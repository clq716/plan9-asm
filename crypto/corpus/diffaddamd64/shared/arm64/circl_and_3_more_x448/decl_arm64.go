package x448

// Elt is a field element, 56 bytes in little-endian order.
type Elt [56]byte

// diffAdd performs one right-to-left step with a precomputed multiple of the base
// point on w = (mu,x1,z1,x2,z2): it exchanges (x1,z1) and (x2,z2) if b is not zero
// and then replaces (x1,z1) by the differential addition that uses mu. w[3] and
// w[4] keep the exchanged values.
// All values are taken modulo 2^448-2^224-1. Inputs may be any 448-bit value; results
// are below 2^448 but not fully reduced and are the same bytes the amd64 version
// returns. w[0] is not written. The time does not depend on b or on the values.
//
// The CPU must have SVE. The fast code, which runs SVE and scalar instructions side
// by side, is written for 256-bit vectors; with any other vector length the function
// continues in diffAddScalar and gives the same results.
//
//go:noescape
func diffAdd(w *[5]Elt, b uint)

// diffAddScalar is the same function with general registers only. It runs on every
// arm64 CPU.
//
//go:noescape
func diffAddScalar(w *[5]Elt, b uint)
