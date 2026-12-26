//go:build plan9_record

package matfuncs

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: ExpAVX32},
	{Name: "sse2", Fn: func(x, y []float32) { // four floats per call
		ExpSSE32(x, y)
		ExpSSE32(x[4:], y[4:])
	}},
}
