package tschecksum

// checksumNEON returns the ones' complement sum (RFC 1071) of the big-endian
// 16-bit words of b and initial, with the carries folded in and without the
// final complement. An odd last byte is the high byte of a word. Every length is
// valid; the sum is exact for all of them, while the AVX2 and SSE2 originals can
// lose carries above 512 KiB. Nothing outside b is read.
//
//go:noescape
func checksumNEON(b []byte, initial uint16) uint16
