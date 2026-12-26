//go:build plan9_record

package matfuncs

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: SubAVX64},
	{Name: "sse", Fn: SubSSE64},
}
