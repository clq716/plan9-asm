package flate

import (
	"testing"
	"unsafe"

	"plan9asm/corpus/decodehuffmanasmarchv3/fastgo_flate/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: decodeHuffmanAsmArchV3}}

func init() {
	others = append(others, func(state *inflate, output []byte, offset int) (written int, errno int) {
		return upstream.Decode(unsafe.Pointer(state), output, offset)
	})
}

// TestPortShort has inputs that are too short for the first load, for which the
// result of the original is undefined: nothing is decoded.
func TestPortShort(t *testing.T) {
	for n := 0; n < 16; n++ {
		for have := 0; have <= 64; have++ {
			if n >= 8+(64-have)/8 {
				continue
			}
			st := golden.New[inflate](n)
			in := golden.Place[byte](n, n)
			*st = inflate{input: in, bits: 0x123456789abcdef, bitsLen: int32(have), writeOverflowLits: 1, writeOverflowLen: 1}
			written, errno := decodeHuffmanAsmArchV3(st, golden.Place[byte](n, 10+outBufferSlop)[:10], 7)
			if written != 7 || errno != 1 || st.bits != 0x123456789abcdef || int(st.bitsLen) != have || len(st.input) != n ||
				st.writeOverflowLits != 0 || st.writeOverflowLen != 0 {
				t.Fatalf("%d bytes, %d bits: written %d errno %d, %d bytes and %d bits left", n, have, written, errno, len(st.input), st.bitsLen)
			}
		}
	}
}
