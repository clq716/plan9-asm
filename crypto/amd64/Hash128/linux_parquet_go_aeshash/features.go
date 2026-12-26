package aeshash

import (
	"os"
	"slices"
	"strings"
)

// Only enable optional instruction paths if all reported processors advertise them.
func hasCPU(required ...string) bool {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	found := false
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "flags" {
			continue
		}
		found = true
		flags := strings.Fields(value)
		for _, f := range required {
			if !slices.Contains(flags, f) {
				return false
			}
		}
	}
	return found
}

var available = hasCPU("aes", "ssse3", "sse4_1")
var aeskeysched [48]byte
