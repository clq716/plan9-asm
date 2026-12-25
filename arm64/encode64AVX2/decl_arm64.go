package base58

// encode64NEON writes the base58 text of the 64-byte big-endian number at src
// to dst, with one '1' for every leading zero byte, and returns its length
// (64 to 88). The bytes of dst after the text may be overwritten with anything.
// dst must not overlap src. The running time depends on the value: small
// numbers and about one in a million others take a slower path.
//
//go:noescape
func encode64NEON(src *[64]byte, dst *[96]byte) int
