//go:build plan9_record

// Origin: the tables from solana-foundation/solana-go, base58/avx2_amd64.go and tables.go (Apache-2.0).

package base58

import "plan9asm/internal/golden"

// Declared in the original's test files.

func rep32(b ...byte) (out [32]byte) {
	for i := range out {
		out[i] = b[i%len(b)]
	}
	return
}

var (
	avxIota  = rep32(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
	avxP     = rep32(0, 1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 0x80, 0x80, 0x80, 0x80)
	avxQ     = rep32(4, 0x80, 0x80, 0x80, 9, 0x80, 0x80, 0x80, 14, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80)
	avxW1    = rep32(58, 1)
	avxW2    = rep32(0x24, 0x0D, 1, 0)
	avxLoNib = rep32(20, 31, 31, 31, 31, 31, 31, 31, 31, 29, 30, 10, 2, 10, 10, 8)
	avxHiNib = rep32(0, 0, 0, 1, 2, 4, 8, 16, 0, 0, 0, 0, 0, 0, 0, 0)
	avxB64   = rep32(64)
	avxB73   = rep32(73)
	avxB79   = rep32(79)
	avxB96   = rep32(96)
	avxB108  = rep32(108)
	avxBm6   = rep32(0xFA)
	avxBm7   = rep32(0xF9)
	avxBm49  = rep32(0xCF)
	avxB15   = rep32(0x0F)
	avxD58   = rep32(58, 0, 0, 0)
)

var decTable32q = [9][8]uint64{

	{1277, 2650397687, 3801011509, 2074386530, 3248244966, 687255411, 2959155456, 0},
	{0, 8360, 1184754854, 3047609191, 3418394749, 132556120, 1199103528, 0},
	{0, 0, 54706, 2996985344, 1834629191, 3964963911, 485140318, 1073741824},
	{0, 0, 0, 357981, 1476998812, 3337178590, 1483338760, 4194304000},
	{0, 0, 0, 0, 2342503, 3052466824, 2595180627, 17825792},
	{0, 0, 0, 0, 0, 15328518, 1933902296, 4063920128},
	{0, 0, 0, 0, 0, 0, 100304420, 3355157504},
	{0, 0, 0, 0, 0, 0, 0, 656356768},
	{0, 0, 0, 0, 0, 0, 0, 1},
}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: decode32AVX2},
}
