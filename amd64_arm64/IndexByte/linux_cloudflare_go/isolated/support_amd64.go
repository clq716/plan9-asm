//go:build amd64

package bytealg

// offsetX86HasAVX2 is the byte offset of HasAVX2 in the Go runtime's
// internal/cpu.X86 struct as laid out by Go 1.26.10 ($GOROOT/src/internal/cpu/cpu.go):
// CacheLinePad[64] followed by 35 bool fields; HasAVX2 is field index
// 4 after the padding (64 + 4 = 68).
// The combined test copy's index helper references
// internal∕cpu·X86+const_offsetX86HasAVX2(SB), which go_asm.h derives from this
// package constant. cpuflag_amd64_test.go cross-checks the byte at this offset
// against Linux /proc/cpuinfo.
const offsetX86HasAVX2 = 68

func cpuFlagByte() bool
