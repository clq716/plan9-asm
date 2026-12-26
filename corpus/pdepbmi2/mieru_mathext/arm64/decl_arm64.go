package mathext

// pdep puts the lowest bits of x, in order, at the positions of the set bits of
// mask and clears all others (PDEP of BMI2). It is defined for every input and
// its running time depends on neither argument.
//
//go:noescape
func pdep(x, mask uint64) uint64
