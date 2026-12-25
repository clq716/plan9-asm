package x448

// Elt is a field element, 56 bytes in little-endian order.
type Elt [56]byte

// ladderStep performs one combined step of the Montgomery ladder for Curve448
// on w = (x1,x2,z2,x3,z3), where x1 is the affine difference of the two points:
// (x3,z3) becomes the sum of (x2,z2) and (x3,z3), and (x2,z2) becomes twice the
// old (x2,z2) for b == 0 or twice the old (x3,z3) for any other b.
// All values are taken modulo 2^448-2^224-1. Inputs may be any 448-bit value; results
// are below 2^448 but not fully reduced and are the same bytes the amd64 version
// returns. w[0] is not written. The time does not depend on b or on the values.
//
// The CPU must have SVE. The fast code, which runs SVE and scalar instructions side
// by side, is written for 256-bit vectors; with any other vector length the function
// continues in ladderStepScalar and gives the same results.
//
//go:noescape
func ladderStep(w *[5]Elt, b uint)

// ladderStepScalar is the same function with general registers only. It runs on every
// arm64 CPU.
//
//go:noescape
func ladderStepScalar(w *[5]Elt, b uint)
