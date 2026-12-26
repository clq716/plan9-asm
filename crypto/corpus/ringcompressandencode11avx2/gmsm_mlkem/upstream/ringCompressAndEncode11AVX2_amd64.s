// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"

// Attribution: The AVX2 vectorization approach used by
// samplePolyCBD2AVX2/samplePolyCBD3AVX2/decodeAndDecompressU11AVX2/decodeAndDecompressU10AVX2
// in this file is inspired by the CRYSTALS-Kyber project: https://github.com/pq-crystals/kyber

DATA nttConsts<>+0x00(SB)/2, $3329 // q
DATA nttConsts<>+0x02(SB)/2, $3327 // qNegInv
DATA nttConsts<>+0x04(SB)/2, $1    // one
DATA nttConsts<>+0x06(SB)/2, $1353 // rr = r^2 mod q (fromMont: MontMul(x, rr) = x*r)
DATA nttConsts<>+0x08(SB)/2, $1441 // inverse NTT final scale for Montgomery acc path: 128⁻¹*r² mod q
GLOBL nttConsts<>(SB), RODATA, $10
#define oneConst nttConsts<>+0x04(SB)

DATA compressEncodeMulV<>+0x00(SB)/2, $20159
GLOBL compressEncodeMulV<>(SB), RODATA, $2

DATA compressEncode11Off<>+0x00(SB)/2, $0x0024
GLOBL compressEncode11Off<>(SB), RODATA, $2

DATA compressEncode11SllvdIdx<>+0x00(SB)/8, $0x000000000000000a
GLOBL compressEncode11SllvdIdx<>(SB), RODATA, $8

DATA compressEncode11SrlvdIdx<>+0x00(SB)/8, $0x000000000000000a
DATA compressEncode11SrlvdIdx<>+0x08(SB)/8, $0x000000000000001e
GLOBL compressEncode11SrlvdIdx<>(SB), RODATA, $16

DATA compressEncode11Shift2<>+0x00(SB)/4, $0x08000001
GLOBL compressEncode11Shift2<>(SB), RODATA, $4

DATA compressEncode11ShuffleIdx<>+0x00(SB)/8, $0x0706050403020100
DATA compressEncode11ShuffleIdx<>+0x08(SB)/8, $0xffffffffff0a0908
DATA compressEncode11ShuffleIdx<>+0x10(SB)/8, $0xffff0a0908070605
DATA compressEncode11ShuffleIdx<>+0x18(SB)/8, $0x040302010000ffff
GLOBL compressEncode11ShuffleIdx<>(SB), RODATA, $32

// ringCompressAndEncode11AVX2 computes ByteEncode_11(Compress_11(f)).
//
// For each coefficient x in [0, q):
//   c = compress(x, 11) = round((2048*x)/q) mod 2048.
//
// Vector math used here follows the same fixed-point scheme as encode10,
// but with one extra output bit:
//   t1 = high16((x << 3) * 20159)                  [approximates (128*x)/q]
//   c  = round((t1 * 8192) / 2^15) with correction [computes compress(x, 11)]
//
// Since 20159/2^22 approximates 16/q, shifting x by 3 first gives an
// approximation to 128/q; the final VPMULHRSW by 8192 scales that to 2048/q.
// The VPADDW/VPANDN/VPSRLW sequence applies the same correction used by the
// generic implementation so rounding matches exactly on x in [0, 3328].
//
// Packing layout matches generic ByteEncode_11:
//   every 2 coefficients (22 bits total) are serialized into 11 bytes,
//   little-endian bit order within each byte.
//
// Logically, the main loop handles 16 coefficients -> 22 output bytes per
// iteration. The store sequence is wider: VMOVDQU writes 16 bytes and MOVQ
// writes 8 more, so each main-loop iteration physically stores 24 bytes and
// over-writes the first 2 bytes of the next iteration's output region. That is
// safe because CX advances by 22 and the next iteration (or the tail) rewrites
// those 2 bytes with the correct values.
//
// The tail handles the final 16 coefficients -> 22 bytes. It uses the same
// pipeline, but commits exactly 22 bytes via 16 + 4 + 2 stores, which avoids a
// final 24-byte over-store past the end of the 352-byte output buffer.
//
// func ringCompressAndEncode11AVX2(out []byte, f *ringElement)
TEXT ·ringCompressAndEncode11AVX2(SB), NOSPLIT, $0
	MOVQ out_base+0(FP), AX
	MOVQ f_base+24(FP), BX

	VPBROADCASTW oneConst, Y0
	VPBROADCASTW compressEncodeMulV<>(SB), Y7           // Y7 = 20159 (fixed-point approx of 16/q)
	VPSLLW $3, Y7, Y8                                    // Y8 = 20159 << 3 = 161272 (fixed-point approx of 128/q)
	VPSLLW $13, Y0, Y9                                   // Y9 = 8192 (shift for rounding)
	VPSLLW $11, Y0, Y10                                  // Y10 = 2048
	VPSUBW Y0, Y10, Y10                                  // Y10 = 2047 (11-bit mask)
	VPBROADCASTW compressEncode11Off<>(SB), Y11          // 0x24 
	VPBROADCASTQ compressEncode11SllvdIdx<>(SB), Y12     // 10
	VBROADCASTI128 compressEncode11SrlvdIdx<>(SB), Y13
	VPBROADCASTD compressEncode11Shift2<>(SB), Y14       // 0x08000000 for MADDWD
	VMOVDQU compressEncode11ShuffleIdx<>(SB), Y15

	XORQ DI, DI
	XORQ CX, CX

ring_compress_encode_loop:
	CMPQ DI, $480
	JGE ring_compress_encode_tail

	// Load 16 coefficients (32 bytes = 16 x int16 lanes).
	VMOVDQU (BX)(DI*1), Y0

	// Compute t2 = high16(x * 161272) ~= (128*x)/q.
	VPMULLW Y8, Y0, Y1

	// Load correction threshold (x + 0x24).
	VPADDW Y11, Y0, Y2

	// Compute t1 = high16((x << 3) * 20159) ~= (128*x)/q.
	VPSLLW $3, Y0, Y0
	VPMULHW Y7, Y0, Y0

	// Rounding correction: detect whether t2 crosses threshold.
	VPSUBW Y2, Y1, Y2
	VPANDN Y2, Y1, Y1
	VPSRLW $15, Y1, Y1

	// Apply correction, then round to nearest using 8192 scale.
	VPSUBW Y1, Y0, Y0
	VPMULHRSW Y9, Y0, Y0

	// Keep low 11 bits: c &= 0x7FF.
	VPAND Y10, Y0, Y0

	// Bit-pack stage:
	// 1) VPMADDWD combines adjacent 11-bit values into 32-bit lanes.
	// 2) VPSLLVD/VPSRLVQ aligns bit fields.
	// 3) VPSRLDQ+VPSLLQ carries cross-lane high bits.
	// 4) VPSHUFB compacts bytes to ByteEncode_11 layout.
	VPMADDWD Y14, Y0, Y0
	VPSLLVD Y12, Y0, Y0
	VPSRLDQ $8, Y0, Y1
	VPSRLVQ Y13, Y0, Y0
	VPSLLQ $34, Y1, Y1
	VPADDQ Y1, Y0, Y0
	VPSHUFB Y15, Y0, Y0

	// Blend low/high 128-bit halves for contiguous output bytes.
	VEXTRACTI128 $1, Y0, X1
	VPBLENDVB X15, X1, X0, X0

	// Physical stores: 16 + 8 bytes (next iteration rewrites overlap).
	VMOVDQU X0, (AX)(CX*1)
	MOVQ X1, 16(AX)(CX*1)

	ADDQ $32, DI
	ADDQ $22, CX
	JMP ring_compress_encode_loop

ring_compress_encode_tail:
	// Final 16 coefficients -> 22 bytes. Reuse the same packing pipeline, but
	// finish with exact-width stores (16 + 4 + 2) to avoid over-store at end.
	VMOVDQU (BX)(DI*1), Y0
	VPMULLW Y8, Y0, Y1
	VPADDW Y11, Y0, Y2
	VPSLLW $3, Y0, Y0
	VPMULHW Y7, Y0, Y0
	VPSUBW Y2, Y1, Y2
	VPANDN Y2, Y1, Y1
	VPSRLW $15, Y1, Y1
	VPSUBW Y1, Y0, Y0
	VPMULHRSW Y9, Y0, Y0
	VPAND Y10, Y0, Y0
	VPMADDWD Y14, Y0, Y0
	VPSLLVD Y12, Y0, Y0
	VPSRLDQ $8, Y0, Y1
	VPSRLVQ Y13, Y0, Y0
	VPSLLQ $34, Y1, Y1
	VPADDQ Y1, Y0, Y0
	VPSHUFB Y15, Y0, Y0
	VEXTRACTI128 $1, Y0, X1
	VPBLENDVB X15, X1, X0, X0
	VMOVDQU X0, (AX)(CX*1)
	MOVL X1, 16(AX)(CX*1)
	PEXTRW $2, X1, R8
	MOVW R8, 20(AX)(CX*1)

	VZEROUPPER	
	RET
