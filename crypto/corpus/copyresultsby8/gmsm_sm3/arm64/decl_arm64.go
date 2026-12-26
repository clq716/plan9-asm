package sm3

// copyResultsBy8 copies the 64 words at dig to the 256 bytes at p with the
// bytes of every word reversed: SM3 states in host order become digests.
//
// All words are read before the first one is written, so the two areas may
// overlap in any way. p needs no alignment.
//
//go:noescape
func copyResultsBy8(dig *uint32, p *byte)
