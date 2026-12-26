//go:build amd64

package rtsecret

import (
	"os"
	"strings"
	"testing"
)

func TestCPUFlagOffset(t *testing.T) {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	has := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		for _, f := range strings.Fields(line) {
			has[f] = true
		}
		break
	}
	if len(has) == 0 {
		t.Fatalf("no flags line in /proc/cpuinfo")
	}
	wantAVX := has["avx"] && has["xsave"]
	wantAVX512 := has["avx512f"] && has["avx512cd"] && has["avx512bw"] && has["avx512dq"] && has["avx512vl"]
	if got := cpuAVXFlag(); got != wantAVX {
		t.Fatalf("internal/cpu.X86+%d HasAVX byte = %v, Linux cpuinfo avx=%v xsave=%v (Go internal/cpu layout mismatch?)", offsetX86HasAVX, got, has["avx"], has["xsave"])
	}
	if got := cpuAVX512Flag(); got != wantAVX512 {
		t.Fatalf("internal/cpu.X86+%d HasAVX512 byte = %v, Linux cpuinfo avx512f/cd/bw/dq/vl = %v/%v/%v/%v/%v (Go internal/cpu layout mismatch?)", offsetX86HasAVX512, got, has["avx512f"], has["avx512cd"], has["avx512bw"], has["avx512dq"], has["avx512vl"])
	}
}
