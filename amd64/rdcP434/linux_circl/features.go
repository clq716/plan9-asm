package p434

import (
	"os"
	"runtime"
	"strings"
)

// Keep the assembly's native fallback if CPU capabilities are unavailable.
var HasADXandBMI2 = cpuSupports("adx", "bmi2")

func cpuSupports(required ...string) bool {
	if runtime.GOARCH != "amd64" || runtime.GOOS != "linux" {
		return false
	}
	raw, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	found := false
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "flags" {
			continue
		}
		flags := " " + strings.Join(strings.Fields(value), " ") + " "
		for _, f := range required {
			if !strings.Contains(flags, " "+f+" ") {
				return false
			}
		}
		found = true
	}
	return found
}
