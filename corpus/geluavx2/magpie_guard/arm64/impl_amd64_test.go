//go:build plan9_record

package guard

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: geluAVX2},
}
