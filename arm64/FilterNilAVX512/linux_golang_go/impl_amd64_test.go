package scan

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx512", Need: "avx512f popcnt", Fn: FilterNilAVX512}}
