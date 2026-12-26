package calc

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// Require advertised CPU capabilities before entering an ISA-specific implementation.
func Require___euclideanDistance32_AVX(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2 pni" == "" {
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
	for _, f := range strings.Fields("avx avx2 pni") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}

func Require___euclideanDistance32_AVX512(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2 avx512f" == "" {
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
	for _, f := range strings.Fields("avx avx2 avx512f") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}

func Require___euclideanDistance32_AVX512_FMA(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2 avx512f fma" == "" {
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
	for _, f := range strings.Fields("avx avx2 avx512f fma") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}

func Require___euclideanDistance32_AVX_FMA(tb testing.TB) {
	tb.Helper()
	if runtime.GOARCH != "amd64" || "avx avx2 fma pni" == "" {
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
	for _, f := range strings.Fields("avx avx2 fma pni") {
		if !available[f] {
			tb.Skipf("missing CPU feature %s", f)
		}
	}
}
