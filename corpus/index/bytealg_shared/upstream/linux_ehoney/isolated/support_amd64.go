//go:build amd64

package bytealg

// offsetX86HasSSE42 is the byte offset of HasSSE42 in the Go runtime's
// internal/cpu.X86 struct as laid out by Go 1.26.10 ($GOROOT/src/internal/cpu/cpu.go):
// CacheLinePad[64] followed by 35 bool fields; HasSSE42 is field index
// 33 after the padding (64 + 33 = 97).
// The combined test copy's index helper references
// internal∕cpu·X86+const_offsetX86HasSSE42(SB), which go_asm.h derives from this
// package constant. cpuflag_amd64_test.go cross-checks the byte at this offset
// against Linux /proc/cpuinfo.
const offsetX86HasSSE42 = 97

func cpuFlagByte() bool
