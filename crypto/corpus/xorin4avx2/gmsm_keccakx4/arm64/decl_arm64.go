package keccakx4

// State4 holds four interleaved Keccak-f[1600] states: State4[4*i+j] is lane i
// of state j.
type State4 [100]uint64

// xorIn4NEON XORs the first 8*lanes bytes of in0 to in3 into the four states,
// taking every 8 bytes as a little-endian 64-bit lane. lanes is at most 25;
// zero or less changes nothing. The inputs need no alignment, may be the same,
// and must not overlap the state.
//
//go:noescape
func xorIn4NEON(state *State4, in0, in1, in2, in3 *byte, lanes int)
