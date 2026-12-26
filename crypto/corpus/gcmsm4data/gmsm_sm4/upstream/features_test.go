//go:build linux && (amd64 || arm64)

package sm4

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func requireCPU(t testing.TB) {
	t.Helper()
	need := "pclmulqdq sse4_1 ssse3"
	if runtime.GOARCH == "arm64" {
		need = "pmull"
	}
	if need == "" {
		return
	}
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Skipf("CPU flags unavailable: %v", err)
	}
	first, _, _ := strings.Cut(string(data), "\n\n")
	have := " " + strings.Join(strings.Fields(first), " ") + " "
	for _, flag := range strings.Fields(need) {
		if !strings.Contains(have, " "+flag+" ") {
			t.Skipf("requires %s", flag)
		}
	}
}
