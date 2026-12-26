// Copryright (C) 2019 Yawning Angel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// +build !noasm

#include "textflag.h"

DATA ·chacha_constants<>+0x00(SB)/4, $0x61707865
DATA ·chacha_constants<>+0x04(SB)/4, $0x3320646E
DATA ·chacha_constants<>+0x08(SB)/4, $0x79622D32
DATA ·chacha_constants<>+0x0c(SB)/4, $0x6B206574
DATA ·chacha_constants<>+0x10(SB)/8, $0x0504070601000302
DATA ·chacha_constants<>+0x18(SB)/8, $0x0D0C0F0E09080B0A
DATA ·chacha_constants<>+0x20(SB)/8, $0x0605040702010003
DATA ·chacha_constants<>+0x28(SB)/8, $0x0E0D0C0F0A09080B
GLOBL ·chacha_constants<>(SB), (NOPTR+RODATA), $48

// func hChaChaAVX2(key, nonce []byte, dst *byte)
TEXT ·hChaChaAVX2(SB), NOSPLIT|NOFRAME, $0-56
	MOVQ key+0(FP), DI
	MOVQ nonce+24(FP), SI
	MOVQ dst+48(FP), DX

	MOVL $20, CX

	LEAQ    ·chacha_constants<>(SB), AX
	VMOVDQA 0(AX), X0
	VMOVDQA 16(AX), X6
	VMOVDQA 32(AX), X5

	VMOVDQU 0(DI), X1
	VMOVDQU 16(DI), X2
	VMOVDQU 0(SI), X3

hhacha_mainloop_avx2:
	VPADDD  X0, X1, X0
	VPXOR   X3, X0, X3
	VPSHUFB X6, X3, X3
	VPADDD  X2, X3, X2
	VPXOR   X1, X2, X1
	VPSLLD  $12, X1, X4
	VPSRLD  $20, X1, X1
	VPXOR   X1, X4, X1
	VPADDD  X0, X1, X0
	VPXOR   X3, X0, X3
	VPSHUFB X5, X3, X3
	VPADDD  X2, X3, X2
	VPXOR   X1, X2, X1
	VPSLLD  $7, X1, X4
	VPSRLD  $25, X1, X1
	VPSHUFD $0x93, X0, X0
	VPXOR   X1, X4, X1
	VPSHUFD $0x4e, X3, X3
	VPADDD  X0, X1, X0
	VPXOR   X3, X0, X3
	VPSHUFB X6, X3, X3
	VPSHUFD $0x39, X2, X2
	VPADDD  X2, X3, X2
	VPXOR   X1, X2, X1
	VPSLLD  $12, X1, X4
	VPSRLD  $20, X1, X1
	VPXOR   X1, X4, X1
	VPADDD  X0, X1, X0
	VPXOR   X3, X0, X3
	VPSHUFB X5, X3, X3
	VPADDD  X2, X3, X2
	VPXOR   X1, X2, X1
	VPSHUFD $0x39, X0, X0
	VPSLLD  $7, X1, X4
	VPSHUFD $0x4e, X3, X3
	VPSRLD  $25, X1, X1
	VPSHUFD $0x93, X2, X2
	VPXOR   X1, X4, X1
	SUBL    $2, CX
	JNE     hhacha_mainloop_avx2

	VMOVDQU X0, (DX)
	VMOVDQU X3, 16(DX)

	VZEROUPPER
	RET
