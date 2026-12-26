package sm4

import _ "unsafe" // for go:linkname

var rcon = [18]uint64{
	0x0A7FC3B6D5A01C69, 0x3045F98CEF9A2653, // m1l
	0xC35BF46CAF379800, 0x68F05FC7049C33AB, // m1h
	0x9A950A05FEF16E61, 0x0E019E916A65FAF5, // m2l
	0x892D69CD44E0A400, 0x2C88CC68E14501A5, // m2h
	0x0605040702010003, 0x0E0D0C0F0A09080B, // r08
	0x0504070601000302, 0x0D0C0F0E09080B0A, // r16
	0x0407060500030201, 0x0C0F0E0D080B0A09, // r24
	0x0B0E0104070A0D00, 0x0306090C0F020508, // inverse shift rows
	0x56aa3350a3b1bac6, 0xb27022dc677d9197, // fk
}

const BlockSize = 16

//go:noescape
func decryptSm4Xts(xk *uint32, tweak *[BlockSize]byte, dst, src []byte, isGB bool)

// decryptSm4XtsAES is the official code, used when the CPU lacks the SM4 instructions.
//
//go:noescape
func decryptSm4XtsAES(xk *uint32, tweak *[BlockSize]byte, dst, src []byte, isGB bool)

// useSM4E selects the SM4E code; false on CPUs without the SM4 instructions.
var useSM4E = hwcap()&hwcapSM4 != 0

const hwcapSM4 = 1 << 19 // HWCAP_SM4 in AT_HWCAP on linux/arm64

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
