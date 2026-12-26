package aes

// CnSingleRoundAsm applies one full AES encryption round (SubBytes, ShiftRows,
// MixColumns, XOR of the 16 bytes at rkeys) to the 16 bytes at src and stores
// 16 bytes at dst. dst may equal src or rkeys, and no alignment is needed. The
// CPU must have the AES instructions.
//
//go:noescape
func CnSingleRoundAsm(dst, src *uint64, rkeys *uint64)
