package base58

// decode32NEON decodes the n base58 characters at s, 32 <= n <= 44 (not
// checked), to a 32-byte big-endian number at dst. It returns 0 on success, 1
// if a character is not in the alphabet (dst is not changed then) and 2 if the
// value does not fit, dst then holds the value modulo 2^256. Whether the
// number of leading '1' characters equals the number of leading zero bytes is
// for the caller to check. Reads exactly n bytes at s. dst may overlap s.
// The CPU must have the dot product instructions (FEAT_DotProd).
//
//go:noescape
func decode32NEON(s *byte, n int, dst *[32]byte) int
