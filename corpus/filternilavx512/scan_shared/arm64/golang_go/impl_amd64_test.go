//go:build plan9_record

package scan

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx512", Need: "avx512f popcnt", Fn: FilterNilAVX512}}
