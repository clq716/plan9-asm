package huff0

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: decompress4x_8b_main_loop}}
