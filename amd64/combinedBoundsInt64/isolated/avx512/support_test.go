package parquet

import (
	"os"
	"strings"
	"testing"
)

func cpuFlags(tb testing.TB) map[string]bool {
	tb.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		tb.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		m := map[string]bool{}
		for _, f := range strings.Fields(line) {
			m[f] = true
		}
		return m
	}
	tb.Fatalf("no flags line in /proc/cpuinfo")
	return nil
}

func cpuHasAVX512VL(tb testing.TB) bool {
	f := cpuFlags(tb)
	return f["avx512f"] && f["avx512vl"] && f["avx512bw"] && f["avx512dq"] && f["avx2"] && f["xsave"]
}

func refBoundsInt64(data []int64) (min, max int64) {
	for i, v := range data {
		if i == 0 || v < min {
			min = v
		}
		if i == 0 || v > max {
			max = v
		}
	}
	return min, max
}

func needAVX512VL(t *testing.T) {
	t.Helper()
	if !cpuHasAVX512VL(t) {
		t.Fatalf("CPU does not report AVX512F/VL/BW/DQ; cannot execute AVX-512 kernel")
	}
}
