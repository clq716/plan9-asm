//go:build amd64

package rtsecret

// Byte offsets of HasAVX and HasAVX512 in the Go runtime's internal/cpu.X86
// struct as laid out by Go 1.26.10 ($GOROOT/src/internal/cpu/cpu.go):
// CacheLinePad[64] then HasAES(64), HasADX(65), HasAVX(66), HasAVXVNNI(67),
// HasAVX2(68), HasAVX512(69).
const (
	offsetX86HasAVX    = 66
	offsetX86HasAVX512 = 69
)

func cpuAVXFlag() bool
func cpuAVX512Flag() bool
