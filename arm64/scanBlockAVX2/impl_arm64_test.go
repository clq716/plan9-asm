package decoder

import (
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/scanBlockAVX2/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: scanBlockNEON}}

func BenchmarkPortUpstream(b *testing.B) {
	portBench(b, []golden.Impl[portFn]{{Name: "upstream", Need: "asimd", Fn: func(p unsafe.Pointer, m *scanMasks) {
		upstream.ScanBlockNEON(p, unsafe.Pointer(m))
	}}})
}
