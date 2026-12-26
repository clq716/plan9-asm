package keccakf1600

// f1600x4NEON applies Keccak-f[1600] in place to four interleaved states of 25
// lanes each: state points to 100 words, word 4*i+j is lane i (= x+5*y) of
// state j. rc holds the 24 round constants. If turbo is true, only the last 12
// rounds run (TurboSHAKE, Keccak-p[1600, 12]).
//
// The amd64 version needs a state aligned to 32 bytes; 8 are enough here.
// The CPU must have the SHA3 instructions (FEAT_SHA3).
//
//go:noescape
func f1600x4NEON(state *uint64, rc *[24]uint64, turbo bool)
