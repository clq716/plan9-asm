package keccakx4

// State4 holds four interleaved Keccak-f[1600] states: State4[4*i+j] is lane i
// of state j.
type State4 [100]uint64

// copyOut4NEON writes the first lanes 64-bit lanes of the four states to out0
// to out3 as little-endian bytes, 8*lanes bytes each and nothing beyond.
// lanes is at most 25; zero or less writes nothing. The outputs need no
// alignment and must not overlap the state or each other.
//
//go:noescape
func copyOut4NEON(state *State4, out0, out1, out2, out3 *byte, lanes int)
