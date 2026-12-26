//go:build gc && !noasm && !purego

package lz4block

// cpuHasPrefetchW reports whether the CPU enumerates PREFETCHW
// (CPUID.80000001H:ECX.PRFCHW[bit 8]).
//
//go:noescape
func cpuHasPrefetchW() bool
