//go:build (amd64 || arm64) && gc && !purego

package cell

// sha256Blocks hashes p, a padded message of whole 64-byte blocks (len(p) > 0
// and a multiple of 64), starting from sha256IV, and stores the big-endian
// digest in dst. It reads exactly len(p) bytes of p. It runs the SHA-256
// instructions (ARMv8 SHA2 on arm64, SHA-NI on amd64) and may only be called
// when useSHA256Blocks is set.
//
//go:noescape
func sha256Blocks(dst *Hash, p []byte)
