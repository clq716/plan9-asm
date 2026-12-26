package checksum

// checksumNEON returns the ones' complement sum (RFC 1071) of the big-endian
// 16-bit words of buf and initial, with the carries folded in and without the
// final complement. An odd last byte is the high byte of a word. Every length is
// valid. Nothing outside buf is read.
//
//go:noescape
func checksumNEON(buf []byte, initial uint16) uint16
