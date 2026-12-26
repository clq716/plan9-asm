package delta

// validatePrefixAndSuffixLengthValuesNEON reports in ok whether all prefix[i]
// and suffix[i] with i < len(suffix) are not negative, prefix[i] is at most
// prefix[i-1]+suffix[i-1] (0 for i = 0), and the suffixes add up to at most
// maxLength. The caller guarantees len(prefix) >= len(suffix).
//
// The totals are exact 64-bit sums if ok is true or only maxLength was
// exceeded. After an invalid length they are both 0 if it is among the first
// len&^7 values, and otherwise the sums before it.
func validatePrefixAndSuffixLengthValuesNEON(prefix, suffix []int32, maxLength int) (totalPrefixLength, totalSuffixLength int, ok bool) {
	p, s := validateLengthsNEON(prefix, suffix)
	if p < 0 {
		return ^p, s, false
	}
	return p, s, s <= maxLength
}

// validateLengthsNEON returns the two totals; the bits of totalPrefixLength are
// inverted, which makes it negative, if a length is invalid.
//
//go:noescape
func validateLengthsNEON(prefix, suffix []int32) (totalPrefixLength, totalSuffixLength int)
