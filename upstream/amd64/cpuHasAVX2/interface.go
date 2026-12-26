//go:build gc && !noasm && !purego

package lz4block

// cpuHasAVX2 reports whether the CPU supports AVX2 and the OS saves the
// YMM registers.
//
//go:noescape
func cpuHasAVX2() bool
