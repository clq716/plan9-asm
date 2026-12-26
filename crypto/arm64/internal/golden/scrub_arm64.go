package golden

var (
	hasSVE = Has("sve")
	scrubs uint32
)

// scrub fills the vector, predicate and free general registers with junk.
// Values left there by an earlier call, or by the hashing in this package,
// would otherwise hide that a function does not load its own constants.
// Three of eight calls use the inverted junk, because a register that only
// happens to have a zero sign bit or a short predicate would hide it as well,
// and two of eight clear everything: a flag or a count that is never set may do
// no harm as long as it is not zero.
func scrub() {
	const first, step = 0x5bd1e995a7c3f16d, 0x9e3779b97f4a7c15
	scrubs++
	switch n := scrubs * 0x9e3779b9 >> 29; {
	case n < 3:
		scrubRegisters(hasSVE, false, first, step)
	case n < 6:
		var f, s uint64 = first, step
		scrubRegisters(hasSVE, true, ^f, -s)
	default:
		clearRegisters(hasSVE)
	}
}

func scrubRegisters(sve, invert bool, first, step uint64)

func clearRegisters(sve bool)
