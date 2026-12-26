package aes

// CnRoundsAsm applies ten full AES encryption rounds (SubBytes, ShiftRows,
// MixColumns, XOR of round key i) to the 16 bytes at src and stores 16 bytes at
// dst. There is no initial key and no short last round. The 160 bytes at rkeys
// are used in memory order. dst may equal src, and no alignment is needed. The
// CPU must have the AES instructions.
//
//go:noescape
func CnRoundsAsm(dst, src *uint64, rkeys *uint32)
