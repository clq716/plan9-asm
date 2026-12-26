package sha3

// keccakF1600x4NEON applies the 24 rounds of Keccak-f[1600] in place to four
// states, each stored as 25 little-endian 64-bit lanes without any alignment.
// The same pointer may be passed more than once: every state is permuted once,
// starting from its value before the call. States must not overlap
// otherwise. The CPU must have the SHA3 instructions (FEAT_SHA3).
//
//go:noescape
func keccakF1600x4NEON(a0, a1, a2, a3 *[200]byte)
