// Origin: golang/go, src/crypto/internal/fips140/sha512/sha512block_arm64.s (BSD-3-Clause).

// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Adapted from crypto/internal/fips140/sha512/sha512block_arm64.s of Go 1.26: the
// constants are local to this file, the length is truncated to whole blocks,
// an empty message returns at once and memory is accessed in register pairs.
//
// Based on the Linux Kernel with the following comment:
// Algorithm based on https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/commit/?id=fb87127bcefc17efab757606e1b1e333fd614dd0
// Originally written by Ard Biesheuvel <ard.biesheuvel@linaro.org>

#include "textflag.h"

DATA k512<>+0(SB)/8, $0x428a2f98d728ae22
DATA k512<>+8(SB)/8, $0x7137449123ef65cd
DATA k512<>+16(SB)/8, $0xb5c0fbcfec4d3b2f
DATA k512<>+24(SB)/8, $0xe9b5dba58189dbbc
DATA k512<>+32(SB)/8, $0x3956c25bf348b538
DATA k512<>+40(SB)/8, $0x59f111f1b605d019
DATA k512<>+48(SB)/8, $0x923f82a4af194f9b
DATA k512<>+56(SB)/8, $0xab1c5ed5da6d8118
DATA k512<>+64(SB)/8, $0xd807aa98a3030242
DATA k512<>+72(SB)/8, $0x12835b0145706fbe
DATA k512<>+80(SB)/8, $0x243185be4ee4b28c
DATA k512<>+88(SB)/8, $0x550c7dc3d5ffb4e2
DATA k512<>+96(SB)/8, $0x72be5d74f27b896f
DATA k512<>+104(SB)/8, $0x80deb1fe3b1696b1
DATA k512<>+112(SB)/8, $0x9bdc06a725c71235
DATA k512<>+120(SB)/8, $0xc19bf174cf692694
DATA k512<>+128(SB)/8, $0xe49b69c19ef14ad2
DATA k512<>+136(SB)/8, $0xefbe4786384f25e3
DATA k512<>+144(SB)/8, $0x0fc19dc68b8cd5b5
DATA k512<>+152(SB)/8, $0x240ca1cc77ac9c65
DATA k512<>+160(SB)/8, $0x2de92c6f592b0275
DATA k512<>+168(SB)/8, $0x4a7484aa6ea6e483
DATA k512<>+176(SB)/8, $0x5cb0a9dcbd41fbd4
DATA k512<>+184(SB)/8, $0x76f988da831153b5
DATA k512<>+192(SB)/8, $0x983e5152ee66dfab
DATA k512<>+200(SB)/8, $0xa831c66d2db43210
DATA k512<>+208(SB)/8, $0xb00327c898fb213f
DATA k512<>+216(SB)/8, $0xbf597fc7beef0ee4
DATA k512<>+224(SB)/8, $0xc6e00bf33da88fc2
DATA k512<>+232(SB)/8, $0xd5a79147930aa725
DATA k512<>+240(SB)/8, $0x06ca6351e003826f
DATA k512<>+248(SB)/8, $0x142929670a0e6e70
DATA k512<>+256(SB)/8, $0x27b70a8546d22ffc
DATA k512<>+264(SB)/8, $0x2e1b21385c26c926
DATA k512<>+272(SB)/8, $0x4d2c6dfc5ac42aed
DATA k512<>+280(SB)/8, $0x53380d139d95b3df
DATA k512<>+288(SB)/8, $0x650a73548baf63de
DATA k512<>+296(SB)/8, $0x766a0abb3c77b2a8
DATA k512<>+304(SB)/8, $0x81c2c92e47edaee6
DATA k512<>+312(SB)/8, $0x92722c851482353b
DATA k512<>+320(SB)/8, $0xa2bfe8a14cf10364
DATA k512<>+328(SB)/8, $0xa81a664bbc423001
DATA k512<>+336(SB)/8, $0xc24b8b70d0f89791
DATA k512<>+344(SB)/8, $0xc76c51a30654be30
DATA k512<>+352(SB)/8, $0xd192e819d6ef5218
DATA k512<>+360(SB)/8, $0xd69906245565a910
DATA k512<>+368(SB)/8, $0xf40e35855771202a
DATA k512<>+376(SB)/8, $0x106aa07032bbd1b8
DATA k512<>+384(SB)/8, $0x19a4c116b8d2d0c8
DATA k512<>+392(SB)/8, $0x1e376c085141ab53
DATA k512<>+400(SB)/8, $0x2748774cdf8eeb99
DATA k512<>+408(SB)/8, $0x34b0bcb5e19b48a8
DATA k512<>+416(SB)/8, $0x391c0cb3c5c95a63
DATA k512<>+424(SB)/8, $0x4ed8aa4ae3418acb
DATA k512<>+432(SB)/8, $0x5b9cca4f7763e373
DATA k512<>+440(SB)/8, $0x682e6ff3d6b2b8a3
DATA k512<>+448(SB)/8, $0x748f82ee5defb2fc
DATA k512<>+456(SB)/8, $0x78a5636f43172f60
DATA k512<>+464(SB)/8, $0x84c87814a1f0ab72
DATA k512<>+472(SB)/8, $0x8cc702081a6439ec
DATA k512<>+480(SB)/8, $0x90befffa23631e28
DATA k512<>+488(SB)/8, $0xa4506cebde82bde9
DATA k512<>+496(SB)/8, $0xbef9a3f7b2c67915
DATA k512<>+504(SB)/8, $0xc67178f2e372532b
DATA k512<>+512(SB)/8, $0xca273eceea26619c
DATA k512<>+520(SB)/8, $0xd186b8c721c0c207
DATA k512<>+528(SB)/8, $0xeada7dd6cde0eb1e
DATA k512<>+536(SB)/8, $0xf57d4f7fee6ed178
DATA k512<>+544(SB)/8, $0x06f067aa72176fba
DATA k512<>+552(SB)/8, $0x0a637dc5a2c898a6
DATA k512<>+560(SB)/8, $0x113f9804bef90dae
DATA k512<>+568(SB)/8, $0x1b710b35131c471b
DATA k512<>+576(SB)/8, $0x28db77f523047d84
DATA k512<>+584(SB)/8, $0x32caab7b40c72493
DATA k512<>+592(SB)/8, $0x3c9ebe0a15c9bebc
DATA k512<>+600(SB)/8, $0x431d67c49c100d4c
DATA k512<>+608(SB)/8, $0x4cc5d4becb3e42b6
DATA k512<>+616(SB)/8, $0x597f299cfc657e2a
DATA k512<>+624(SB)/8, $0x5fcb6fab3ad6faec
DATA k512<>+632(SB)/8, $0x6c44198c4a475817
GLOBL k512<>(SB), RODATA|NOPTR, $640

// ROUND2 does two rounds; ab, cd, ef and gh hold the state with the first letter
// in the high lane. gh becomes the new ab and next the new ef.
// SHA512H, VADD and VEXT form the critical chain, about 9 cycles per use.
#define ROUND2(ab, cd, ef, gh, next, k, w) \
	VADD	w.D2, k.D2, V5.D2 \
	VEXT	$8, V5.B16, V5.B16, V5.B16 \
	VEXT	$8, gh.B16, ef.B16, V6.B16 \
	VEXT	$8, ef.B16, cd.B16, V7.B16 \
	VADD	V5.D2, gh.D2, gh.D2 \
	SHA512H	V7.D2, V6, gh \
	VADD	gh.D2, cd.D2, next.D2 \
	SHA512H2	ab.D2, cd, gh

// ROUND2S also replaces w0 = W[i], W[i+1] by W[i+16], W[i+17]. This order of the
// instructions was measured to disturb the critical chain least.
#define ROUND2S(ab, cd, ef, gh, next, k, w0, w1, w4, w5, w7) \
	VADD	w0.D2, k.D2, V5.D2 \
	VEXT	$8, V5.B16, V5.B16, V5.B16 \
	VEXT	$8, gh.B16, ef.B16, V6.B16 \
	VEXT	$8, ef.B16, cd.B16, V7.B16 \
	VADD	V5.D2, gh.D2, gh.D2 \
	VEXT	$8, w5.B16, w4.B16, V5.B16 \
	SHA512SU0	w1.D2, w0.D2 \
	SHA512H	V7.D2, V6, gh \
	SHA512SU1	V5.D2, w7.D2, w0.D2 \
	VADD	gh.D2, cd.D2, next.D2 \
	SHA512H2	ab.D2, cd, gh

// func block(dig *digest, p []byte)
TEXT ·block(SB), NOSPLIT, $0-32
	MOVD	p_len+16(FP), R3
	ANDS	$~127, R3, R3                   // whole blocks only
	BEQ	done
	MOVD	dig+0(FP), R0
	MOVD	p_base+8(FP), R1
	MOVD	$k512<>(SB), R2
	FLDPQ	(R0), (F0, F1)                  // state
	FLDPQ	32(R0), (F2, F3)

	PCALIGN	$32
loop:
	FLDPQ	(R1), (F12, F13)
	FLDPQ	32(R1), (F14, F15)
	FLDPQ	64(R1), (F16, F17)
	FLDPQ	96(R1), (F18, F19)
	ADD	$128, R1, R1
	SUBS	$128, R3, R3
	VMOV	V0.B16, V8.B16                  // state before this block
	VMOV	V1.B16, V9.B16
	VMOV	V2.B16, V10.B16
	VMOV	V3.B16, V11.B16
	VREV64	V12.B16, V12.B16                // big-endian words
	VREV64	V13.B16, V13.B16
	VREV64	V14.B16, V14.B16
	VREV64	V15.B16, V15.B16
	VREV64	V16.B16, V16.B16
	VREV64	V17.B16, V17.B16
	VREV64	V18.B16, V18.B16
	VREV64	V19.B16, V19.B16

	FLDPQ	0(R2), (F20, F21)
	ROUND2S(V0, V1, V2, V3, V4, V20, V12, V13, V16, V17, V19)
	ROUND2S(V3, V0, V4, V2, V1, V21, V13, V14, V17, V18, V12)
	FLDPQ	32(R2), (F22, F23)
	ROUND2S(V2, V3, V1, V4, V0, V22, V14, V15, V18, V19, V13)
	ROUND2S(V4, V2, V0, V1, V3, V23, V15, V16, V19, V12, V14)
	FLDPQ	64(R2), (F24, F25)
	ROUND2S(V1, V4, V3, V0, V2, V24, V16, V17, V12, V13, V15)
	ROUND2S(V0, V1, V2, V3, V4, V25, V17, V18, V13, V14, V16)
	FLDPQ	96(R2), (F26, F27)
	ROUND2S(V3, V0, V4, V2, V1, V26, V18, V19, V14, V15, V17)
	ROUND2S(V2, V3, V1, V4, V0, V27, V19, V12, V15, V16, V18)
	FLDPQ	128(R2), (F20, F21)
	ROUND2S(V4, V2, V0, V1, V3, V20, V12, V13, V16, V17, V19)
	ROUND2S(V1, V4, V3, V0, V2, V21, V13, V14, V17, V18, V12)
	FLDPQ	160(R2), (F22, F23)
	ROUND2S(V0, V1, V2, V3, V4, V22, V14, V15, V18, V19, V13)
	ROUND2S(V3, V0, V4, V2, V1, V23, V15, V16, V19, V12, V14)
	FLDPQ	192(R2), (F24, F25)
	ROUND2S(V2, V3, V1, V4, V0, V24, V16, V17, V12, V13, V15)
	ROUND2S(V4, V2, V0, V1, V3, V25, V17, V18, V13, V14, V16)
	FLDPQ	224(R2), (F26, F27)
	ROUND2S(V1, V4, V3, V0, V2, V26, V18, V19, V14, V15, V17)
	ROUND2S(V0, V1, V2, V3, V4, V27, V19, V12, V15, V16, V18)
	FLDPQ	256(R2), (F20, F21)
	ROUND2S(V3, V0, V4, V2, V1, V20, V12, V13, V16, V17, V19)
	ROUND2S(V2, V3, V1, V4, V0, V21, V13, V14, V17, V18, V12)
	FLDPQ	288(R2), (F22, F23)
	ROUND2S(V4, V2, V0, V1, V3, V22, V14, V15, V18, V19, V13)
	ROUND2S(V1, V4, V3, V0, V2, V23, V15, V16, V19, V12, V14)
	FLDPQ	320(R2), (F24, F25)
	ROUND2S(V0, V1, V2, V3, V4, V24, V16, V17, V12, V13, V15)
	ROUND2S(V3, V0, V4, V2, V1, V25, V17, V18, V13, V14, V16)
	FLDPQ	352(R2), (F26, F27)
	ROUND2S(V2, V3, V1, V4, V0, V26, V18, V19, V14, V15, V17)
	ROUND2S(V4, V2, V0, V1, V3, V27, V19, V12, V15, V16, V18)
	FLDPQ	384(R2), (F20, F21)
	ROUND2S(V1, V4, V3, V0, V2, V20, V12, V13, V16, V17, V19)
	ROUND2S(V0, V1, V2, V3, V4, V21, V13, V14, V17, V18, V12)
	FLDPQ	416(R2), (F22, F23)
	ROUND2S(V3, V0, V4, V2, V1, V22, V14, V15, V18, V19, V13)
	ROUND2S(V2, V3, V1, V4, V0, V23, V15, V16, V19, V12, V14)
	FLDPQ	448(R2), (F24, F25)
	ROUND2S(V4, V2, V0, V1, V3, V24, V16, V17, V12, V13, V15)
	ROUND2S(V1, V4, V3, V0, V2, V25, V17, V18, V13, V14, V16)
	FLDPQ	480(R2), (F26, F27)
	ROUND2S(V0, V1, V2, V3, V4, V26, V18, V19, V14, V15, V17)
	ROUND2S(V3, V0, V4, V2, V1, V27, V19, V12, V15, V16, V18)
	FLDPQ	512(R2), (F20, F21)
	ROUND2(V2, V3, V1, V4, V0, V20, V12)
	ROUND2(V4, V2, V0, V1, V3, V21, V13)
	FLDPQ	544(R2), (F22, F23)
	ROUND2(V1, V4, V3, V0, V2, V22, V14)
	ROUND2(V0, V1, V2, V3, V4, V23, V15)
	FLDPQ	576(R2), (F24, F25)
	ROUND2(V3, V0, V4, V2, V1, V24, V16)
	ROUND2(V2, V3, V1, V4, V0, V25, V17)
	FLDPQ	608(R2), (F26, F27)
	ROUND2(V4, V2, V0, V1, V3, V26, V18)
	ROUND2(V1, V4, V3, V0, V2, V27, V19)

	VADD	V8.D2, V0.D2, V0.D2
	VADD	V9.D2, V1.D2, V1.D2
	VADD	V10.D2, V2.D2, V2.D2
	VADD	V11.D2, V3.D2, V3.D2
	BNE	loop

	FSTPQ	(F0, F1), (R0)
	FSTPQ	(F2, F3), 32(R0)
done:
	RET
