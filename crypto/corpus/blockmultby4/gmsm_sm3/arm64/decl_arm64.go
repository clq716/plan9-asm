package sm3

import _ "unsafe" // for go:linkname

//go:noescape
func blockMultBy4(dig **[8]uint32, p **byte, buffer *byte, blocks int)

// blockMultBy4NEON is the official code, used when the CPU lacks the SM3 instructions.
//
//go:noescape
func blockMultBy4NEON(dig **[8]uint32, p **byte, buffer *byte, blocks int)

// useSM3 selects the code with the SM3 instructions.
var useSM3 = hwcap()&hwcapSM3 != 0

const hwcapSM3 = 1 << 18 // HWCAP_SM3 in AT_HWCAP on linux/arm64

//go:linkname runtime_getAuxv runtime.getAuxv
func runtime_getAuxv() []uintptr

func hwcap() uintptr {
	a := runtime_getAuxv()
	for i := 0; i+1 < len(a); i += 2 {
		if a[i] == 16 { // AT_HWCAP
			return a[i+1]
		}
	}
	return 0
}
