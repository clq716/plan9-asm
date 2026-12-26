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

// func hChaChaSSSE3(key, nonce []byte, dst *byte)
TEXT ·hChaChaSSSE3(SB), NOSPLIT|NOFRAME, $0-56
	MOVQ key+0(FP), DI
	MOVQ nonce+24(FP), SI
	MOVQ dst+48(FP), DX

	MOVL $20, CX

	LEAQ ·chacha_constants<>(SB), AX
	MOVO 0(AX), X0
	MOVO 16(AX), X5
	MOVO 32(AX), X6

	MOVOU 0(DI), X1
	MOVOU 16(DI), X2
	MOVOU 0(SI), X3

hchacha_ssse3_mainloop:
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X5, X3
	PADDD  X3, X2
	PXOR   X2, X1
	MOVO   X1, X4
	PSLLL  $12, X1
	PSRLL  $20, X4
	PXOR   X4, X1
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X6, X3
	PSHUFD $0X93, X0, X0
	PADDD  X3, X2
	PSHUFD $0X4E, X3, X3
	PXOR   X2, X1
	PSHUFD $0X39, X2, X2
	MOVO   X1, X4
	PSLLL  $7, X1
	PSRLL  $25, X4
	PXOR   X4, X1
	SUBQ   $2, CX
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X5, X3
	PADDD  X3, X2
	PXOR   X2, X1
	MOVO   X1, X4
	PSLLL  $12, X1
	PSRLL  $20, X4
	PXOR   X4, X1
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X6, X3
	PSHUFD $0X39, X0, X0
	PADDD  X3, X2
	PSHUFD $0X4E, X3, X3
	PXOR   X2, X1
	PSHUFD $0X93, X2, X2
	MOVO   X1, X4
	PSLLL  $7, X1
	PSRLL  $25, X4
	PXOR   X4, X1
	JA     hchacha_ssse3_mainloop

	MOVOU X0, 0(DX)
	MOVOU X3, 16(DX)

	RET
