//go:build (amd64 || arm64) && !generic && !constantTime

// Values from kyber/pairing/bn254/gfp.go and constants.go.
package bn254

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

type gfP [4]uint64

var p2 = [4]uint64{0x3c208c16d87cfd47, 0x97816a916871ca8d, 0xb85045b68181585d, 0x30644e72e131a029}
var np = [4]uint64{0x87d20782e4866389, 0x9ede7d651eca6ac9, 0xd8afcbd01833da80, 0xf57a22b791888c6b}
var hasBMI2 = hasCPU("bmi2")
