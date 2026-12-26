package huff0

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: decompress1x_main_loop}}
