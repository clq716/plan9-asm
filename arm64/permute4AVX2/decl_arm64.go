package keccakx4

// State4 holds four interleaved Keccak-f[1600] states: State4[4*i+j] is lane i
// (= x+5*y) of state j.
type State4 [100]uint64

// permute4NEON applies the 24 rounds of Keccak-f[1600] to each of the four
// states in place. The CPU must have the SHA3 instructions (FEAT_SHA3).
//
//go:noescape
func permute4NEON(state *State4)
