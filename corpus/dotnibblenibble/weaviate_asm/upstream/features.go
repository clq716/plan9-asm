package asm

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// Require advertised CPU capabilities before entering an ISA-specific implementation.
func Require_dotNibbleNibbleAVX2Asm(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2" == "" {
		return
	}
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		tb.Skip("cannot determine CPU capabilities")
	}
	line, _, _ := strings.Cut(string(data), "\n\n")
	available := map[string]bool{}
	for _, f := range strings.Fields(line) {
		available[f] = true
	}
	for _, f := range strings.Fields("avx avx2") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}

func Require_dotNibbleNibbleVNNI512Asm(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2 avx512_vnni avx512bw avx512f bmi2" == "" {
		return
	}
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		tb.Skip("cannot determine CPU capabilities")
	}
	line, _, _ := strings.Cut(string(data), "\n\n")
	available := map[string]bool{}
	for _, f := range strings.Fields(line) {
		available[f] = true
	}
	for _, f := range strings.Fields("avx avx2 avx512_vnni avx512bw avx512f bmi2") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}
