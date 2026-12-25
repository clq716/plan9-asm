package mathext

// pext collects the bits of x at the positions of the set bits of mask, in
// order, in the lowest bits of the result and clears all others (PEXT of BMI2).
// It is defined for every input and its running time depends on neither argument.
//
//go:noescape
func pext(x, mask uint64) uint64
