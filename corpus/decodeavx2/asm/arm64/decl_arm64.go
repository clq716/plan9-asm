package base64

// decodeNEON decodes blocks of 32 characters to 24 bytes while at least 45 characters
// remain, and stops in front of the first block with a character outside the
// alphabet. It returns the bytes written and the characters consumed.
//
// dst needs room for the result only; the amd64 version writes 8 more bytes. Less than
// 45 characters give 0, 0, on amd64 they are invalid. lut points to 48 bytes with the
// same content as on amd64: distances by high nibble, then flags by low nibble. dst
// may overlap src if it starts where src starts (decoding in place) or before it. Any
// other overlap may give wrong results.
//
//go:noescape
func decodeNEON(dst []byte, src []byte, lut *int8) (int, int)
