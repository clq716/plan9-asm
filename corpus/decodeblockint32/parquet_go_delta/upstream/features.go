package delta

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// Require advertised CPU capabilities before entering an ISA-specific implementation.
func Require_decodeBlockInt32AVX2(tb testing.TB) {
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

func Require_decodeBlockInt32Default(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "" == "" {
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
	for _, f := range strings.Fields("") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}
