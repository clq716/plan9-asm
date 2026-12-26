package pixelconv

// swizzleOpaqueNEON copies pixels from src to dst with bytes 0 and 2 exchanged and byte
// 3 set to 0xff. It handles min(len(dst), len(src)) rounded down to a multiple of 16
// bytes and leaves the rest of dst alone; the caller must continue from that offset,
// not from len &^ 31 as after the AVX2 version, because in place that would exchange 16
// bytes back. No alignment is needed. dst may overlap src if it starts at or before it.
// Any other overlap may give wrong results.
//
//go:noescape
func swizzleOpaqueNEON(dst, src []byte)
