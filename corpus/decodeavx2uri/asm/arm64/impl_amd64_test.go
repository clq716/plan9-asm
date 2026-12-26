//go:build plan9_record

package base64

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx2", Need: "avx2", Fn: func(dst, src []byte, lut *int8) (int, int) {
	// The original writes 8 zero bytes behind every block of 24.
	tmp := make([]byte, len(dst)+8)
	w, r := decodeAVX2URI(tmp, src, lut)
	copy(dst[:w], tmp)
	return w, r
}}}

func init() { portInPlace = decodeAVX2URI }
