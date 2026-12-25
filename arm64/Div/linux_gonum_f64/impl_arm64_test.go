package f64

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: Div},
	{Name: "kernel", Fn: portKernel}, // the assembly for every length
}

func portKernel(dst, s []float64) {
	d := unsafe.SliceData(dst)
	divPtr(d, d, unsafe.SliceData(s), min(len(dst), len(s)))
}
