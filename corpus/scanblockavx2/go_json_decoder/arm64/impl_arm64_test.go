package decoder

import (
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
	"plan9asm/corpus/scanblockavx2/go_json_decoder/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: scanBlockNEON}}

func BenchmarkPortUpstream(b *testing.B) {
	portBench(b, []golden.Impl[portFn]{{Name: "upstream", Need: "asimd", Fn: func(p unsafe.Pointer, m *scanMasks) {
		upstream.ScanBlockNEON(p, unsafe.Pointer(m))
	}}})
}
