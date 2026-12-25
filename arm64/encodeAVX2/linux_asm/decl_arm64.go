package base64

// encodeNEON encodes blocks of 24 bytes to 32 characters, without padding: one block,
// then more while at least 32 bytes of src remain. It returns the bytes written and
// consumed, reads nothing outside src and writes nothing behind the result.
//
// len(src) must be at least 28 (the amd64 version reads out of bounds otherwise; here
// less than 24 bytes give 0, 0) and dst must have room for the result. lut points to 32
// bytes with the same content as on amd64: the distances from a value to its character
// for A-Z, a-z and each value from 52 on. dst may overlap src if the characters written
// end at or before the end of the bytes consumed, that is if dst starts 8 bytes per
// block or more before src. Any other overlap may give wrong results.
//
//go:noescape
func encodeNEON(dst []byte, src []byte, lut *int8) (int, int)
