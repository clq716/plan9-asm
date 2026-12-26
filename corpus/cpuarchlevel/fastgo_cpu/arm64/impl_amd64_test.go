//go:build linux && (plan9_record)

package cpu

import (
	"os"
	"strings"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: cpuArchLevel},
}

// refLevel derives the level from /proc/cpuinfo.
func refLevel() int {
	info, _ := os.ReadFile("/proc/cpuinfo")
	switch {
	case !strings.Contains(string(info), "GenuineIntel"):
		return 0
	case !golden.Has("pni ssse3 fma cx16 sse4_1 sse4_2 popcnt lahf_lm"):
		return 1
	case !golden.Has("bmi1 avx2 bmi2 abm movbe avx f16c"):
		return 2
	case !golden.Has("avx512f avx512dq avx512cd avx512bw avx512vl"):
		return 3
	}
	return 4
}
