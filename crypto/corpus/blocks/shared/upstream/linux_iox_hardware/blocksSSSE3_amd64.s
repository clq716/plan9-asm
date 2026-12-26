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

// func blocksSSSE3(s *[api.StateSize]uint32, in, out []byte)
TEXT ·blocksSSSE3(SB), NOSPLIT, $576-56
	// This is Andrew Moon's SSSE3 ChaCha implementation taken from
	// supercop-20190110, with some minor changes, primarily calling
	// convention and assembly dialect related.

	// Align the stack on a 64 byte boundary.
	MOVQ SP, BP
	ADDQ $64, BP
	ANDQ $-64, BP

	// Go calling convention -> SYSV AMD64 (and a fixup).
	MOVQ s+0(FP), DI       // &s -> DI
	ADDQ $16, DI           // Skip the ChaCha constants in the chachaState.
	MOVQ in+8(FP), SI      // &in[0] -> SI
	MOVQ out+32(FP), DX    // &out[0] -> DX
	MOVQ in_len+16(FP), CX // len(in) -> CX

	// Begin the main body of `chacha_blocks_ssse3`.
	//
	// Mostly a direct translation except:
	//  * The number of rounds is always 20.
	//  * %rbp is used instead of BP.
	LEAQ  ·chacha_constants<>(SB), AX
	MOVO  0(AX), X8
	MOVO  16(AX), X6
	MOVO  32(AX), X7
	MOVOU 0(DI), X9
	MOVOU 16(DI), X10
	MOVOU 32(DI), X11

	// MOVQ 48(DI), AX
	MOVQ $1, R9
	MOVO X8, 0(BP)
	MOVO X9, 16(BP)
	MOVO X10, 32(BP)
	MOVO X11, 48(BP)

	MOVO X6, 80(BP)
	MOVO X7, 96(BP)
	// MOVQ AX, 64(BP)
	CMPQ   CX, $256
	JB     chacha_blocks_ssse3_below256
	PSHUFD $0x00, X8, X0
	PSHUFD $0x55, X8, X1
	PSHUFD $0xaa, X8, X2
	PSHUFD $0xff, X8, X3
	MOVO   X0, 128(BP)
	MOVO   X1, 144(BP)
	MOVO   X2, 160(BP)
	MOVO   X3, 176(BP)
	PSHUFD $0x00, X9, X0
	PSHUFD $0x55, X9, X1
	PSHUFD $0xaa, X9, X2
	PSHUFD $0xff, X9, X3
	MOVO   X0, 192(BP)
	MOVO   X1, 208(BP)
	MOVO   X2, 224(BP)
	MOVO   X3, 240(BP)
	PSHUFD $0x00, X10, X0
	PSHUFD $0x55, X10, X1
	PSHUFD $0xaa, X10, X2
	PSHUFD $0xff, X10, X3
	MOVO   X0, 256(BP)
	MOVO   X1, 272(BP)
	MOVO   X2, 288(BP)
	MOVO   X3, 304(BP)
	PSHUFD $0xaa, X11, X0
	PSHUFD $0xff, X11, X1
	MOVO   X0, 352(BP)
	MOVO   X1, 368(BP)
	JMP    chacha_blocks_ssse3_atleast256

// .p2align 6,,63
// # align to 4 mod 64
// nop;nop;nop;nop;
chacha_blocks_ssse3_atleast256:
	MOVQ 48(BP), AX
	LEAQ 1(AX), R8
	LEAQ 2(AX), R9
	LEAQ 3(AX), R10
	LEAQ 4(AX), BX
	MOVL AX, 320(BP)
	MOVL R8, 4+320(BP)
	MOVL R9, 8+320(BP)
	MOVL R10, 12+320(BP)
	SHRQ $32, AX
	SHRQ $32, R8
	SHRQ $32, R9
	SHRQ $32, R10
	MOVL AX, 336(BP)
	MOVL R8, 4+336(BP)
	MOVL R9, 8+336(BP)
	MOVL R10, 12+336(BP)
	MOVQ BX, 48(BP)

	// MOVQ 64(BP), AX
	MOVQ $20, AX
	MOVO 128(BP), X0
	MOVO 144(BP), X1
	MOVO 160(BP), X2
	MOVO 176(BP), X3
	MOVO 192(BP), X4
	MOVO 208(BP), X5
	MOVO 224(BP), X6
	MOVO 240(BP), X7
	MOVO 256(BP), X8
	MOVO 272(BP), X9
	MOVO 288(BP), X10
	MOVO 304(BP), X11
	MOVO 320(BP), X12
	MOVO 336(BP), X13
	MOVO 352(BP), X14
	MOVO 368(BP), X15

chacha_blocks_ssse3_mainloop1:
	PADDD      X4, X0
	PADDD      X5, X1
	PXOR       X0, X12
	PXOR       X1, X13
	PADDD      X6, X2
	PADDD      X7, X3
	PXOR       X2, X14
	PXOR       X3, X15
	PSHUFB     80(BP), X12
	PSHUFB     80(BP), X13
	PADDD      X12, X8
	PADDD      X13, X9
	PSHUFB     80(BP), X14
	PSHUFB     80(BP), X15
	PADDD      X14, X10
	PADDD      X15, X11
	MOVO       X12, 112(BP)
	PXOR       X8, X4
	PXOR       X9, X5
	MOVO       X4, X12
	PSLLL      $ 12, X4
	PSRLL      $20, X12
	PXOR       X12, X4
	MOVO       X5, X12
	PSLLL      $ 12, X5
	PSRLL      $20, X12
	PXOR       X12, X5
	PXOR       X10, X6
	PXOR       X11, X7
	MOVO       X6, X12
	PSLLL      $ 12, X6
	PSRLL      $20, X12
	PXOR       X12, X6
	MOVO       X7, X12
	PSLLL      $ 12, X7
	PSRLL      $20, X12
	PXOR       X12, X7
	MOVO       112(BP), X12
	PADDD      X4, X0
	PADDD      X5, X1
	PXOR       X0, X12
	PXOR       X1, X13
	PADDD      X6, X2
	PADDD      X7, X3
	PXOR       X2, X14
	PXOR       X3, X15
	PSHUFB     96(BP), X12
	PSHUFB     96(BP), X13
	PADDD      X12, X8
	PADDD      X13, X9
	PSHUFB     96(BP), X14
	PSHUFB     96(BP), X15
	PADDD      X14, X10
	PADDD      X15, X11
	MOVO       X12, 112(BP)
	PXOR       X8, X4
	PXOR       X9, X5
	MOVO       X4, X12
	PSLLL      $ 7, X4
	PSRLL      $25, X12
	PXOR       X12, X4
	MOVO       X5, X12
	PSLLL      $ 7, X5
	PSRLL      $25, X12
	PXOR       X12, X5
	PXOR       X10, X6
	PXOR       X11, X7
	MOVO       X6, X12
	PSLLL      $ 7, X6
	PSRLL      $25, X12
	PXOR       X12, X6
	MOVO       X7, X12
	PSLLL      $ 7, X7
	PSRLL      $25, X12
	PXOR       X12, X7
	MOVO       112(BP), X12
	PADDD      X5, X0
	PADDD      X6, X1
	PXOR       X0, X15
	PXOR       X1, X12
	PADDD      X7, X2
	PADDD      X4, X3
	PXOR       X2, X13
	PXOR       X3, X14
	PSHUFB     80(BP), X15
	PSHUFB     80(BP), X12
	PADDD      X15, X10
	PADDD      X12, X11
	PSHUFB     80(BP), X13
	PSHUFB     80(BP), X14
	PADDD      X13, X8
	PADDD      X14, X9
	MOVO       X15, 112(BP)
	PXOR       X10, X5
	PXOR       X11, X6
	MOVO       X5, X15
	PSLLL      $ 12, X5
	PSRLL      $20, X15
	PXOR       X15, X5
	MOVO       X6, X15
	PSLLL      $ 12, X6
	PSRLL      $20, X15
	PXOR       X15, X6
	PXOR       X8, X7
	PXOR       X9, X4
	MOVO       X7, X15
	PSLLL      $ 12, X7
	PSRLL      $20, X15
	PXOR       X15, X7
	MOVO       X4, X15
	PSLLL      $ 12, X4
	PSRLL      $20, X15
	PXOR       X15, X4
	MOVO       112(BP), X15
	PADDD      X5, X0
	PADDD      X6, X1
	PXOR       X0, X15
	PXOR       X1, X12
	PADDD      X7, X2
	PADDD      X4, X3
	PXOR       X2, X13
	PXOR       X3, X14
	PSHUFB     96(BP), X15
	PSHUFB     96(BP), X12
	PADDD      X15, X10
	PADDD      X12, X11
	PSHUFB     96(BP), X13
	PSHUFB     96(BP), X14
	PADDD      X13, X8
	PADDD      X14, X9
	MOVO       X15, 112(BP)
	PXOR       X10, X5
	PXOR       X11, X6
	MOVO       X5, X15
	PSLLL      $ 7, X5
	PSRLL      $25, X15
	PXOR       X15, X5
	MOVO       X6, X15
	PSLLL      $ 7, X6
	PSRLL      $25, X15
	PXOR       X15, X6
	PXOR       X8, X7
	PXOR       X9, X4
	MOVO       X7, X15
	PSLLL      $ 7, X7
	PSRLL      $25, X15
	PXOR       X15, X7
	MOVO       X4, X15
	PSLLL      $ 7, X4
	PSRLL      $25, X15
	PXOR       X15, X4
	SUBQ       $2, AX
	MOVO       112(BP), X15
	JNZ        chacha_blocks_ssse3_mainloop1
	PADDD      128(BP), X0
	PADDD      144(BP), X1
	PADDD      160(BP), X2
	PADDD      176(BP), X3
	PADDD      192(BP), X4
	PADDD      208(BP), X5
	PADDD      224(BP), X6
	PADDD      240(BP), X7
	PADDD      256(BP), X8
	PADDD      272(BP), X9
	PADDD      288(BP), X10
	PADDD      304(BP), X11
	PADDD      320(BP), X12
	PADDD      336(BP), X13
	PADDD      352(BP), X14
	PADDD      368(BP), X15
	MOVO       X8, 384(BP)
	MOVO       X9, 400(BP)
	MOVO       X10, 416(BP)
	MOVO       X11, 432(BP)
	MOVO       X12, 448(BP)
	MOVO       X13, 464(BP)
	MOVO       X14, 480(BP)
	MOVO       X15, 496(BP)
	MOVO       X0, X8
	MOVO       X2, X9
	MOVO       X4, X10
	MOVO       X6, X11
	PUNPCKHLQ  X1, X0
	PUNPCKHLQ  X3, X2
	PUNPCKHLQ  X5, X4
	PUNPCKHLQ  X7, X6
	PUNPCKLLQ  X1, X8
	PUNPCKLLQ  X3, X9
	PUNPCKLLQ  X5, X10
	PUNPCKLLQ  X7, X11
	MOVO       X0, X1
	MOVO       X4, X3
	MOVO       X8, X5
	MOVO       X10, X7
	PUNPCKHQDQ X2, X0
	PUNPCKHQDQ X6, X4
	PUNPCKHQDQ X9, X8
	PUNPCKHQDQ X11, X10
	PUNPCKLQDQ X2, X1
	PUNPCKLQDQ X6, X3
	PUNPCKLQDQ X9, X5
	PUNPCKLQDQ X11, X7
	ANDQ       SI, SI
	JZ         chacha_blocks_ssse3_noinput1
	MOVOU      0(SI), X2
	MOVOU      16(SI), X6
	MOVOU      64(SI), X9
	MOVOU      80(SI), X11
	MOVOU      128(SI), X12
	MOVOU      144(SI), X13
	MOVOU      192(SI), X14
	MOVOU      208(SI), X15
	PXOR       X2, X5
	PXOR       X6, X7
	PXOR       X9, X8
	PXOR       X11, X10
	PXOR       X12, X1
	PXOR       X13, X3
	PXOR       X14, X0
	PXOR       X15, X4
	MOVOU      X5, 0(DX)
	MOVOU      X7, 16(DX)
	MOVOU      X8, 64(DX)
	MOVOU      X10, 80(DX)
	MOVOU      X1, 128(DX)
	MOVOU      X3, 144(DX)
	MOVOU      X0, 192(DX)
	MOVOU      X4, 208(DX)
	MOVO       384(BP), X0
	MOVO       400(BP), X1
	MOVO       416(BP), X2
	MOVO       432(BP), X3
	MOVO       448(BP), X4
	MOVO       464(BP), X5
	MOVO       480(BP), X6
	MOVO       496(BP), X7
	MOVO       X0, X8
	MOVO       X2, X9
	MOVO       X4, X10
	MOVO       X6, X11
	PUNPCKLLQ  X1, X8
	PUNPCKLLQ  X3, X9
	PUNPCKHLQ  X1, X0
	PUNPCKHLQ  X3, X2
	PUNPCKLLQ  X5, X10
	PUNPCKLLQ  X7, X11
	PUNPCKHLQ  X5, X4
	PUNPCKHLQ  X7, X6
	MOVO       X8, X1
	MOVO       X0, X3
	MOVO       X10, X5
	MOVO       X4, X7
	PUNPCKLQDQ X9, X1
	PUNPCKLQDQ X11, X5
	PUNPCKHQDQ X9, X8
	PUNPCKHQDQ X11, X10
	PUNPCKLQDQ X2, X3
	PUNPCKLQDQ X6, X7
	PUNPCKHQDQ X2, X0
	PUNPCKHQDQ X6, X4
	MOVOU      32(SI), X2
	MOVOU      48(SI), X6
	MOVOU      96(SI), X9
	MOVOU      112(SI), X11
	MOVOU      160(SI), X12
	MOVOU      176(SI), X13
	MOVOU      224(SI), X14
	MOVOU      240(SI), X15
	PXOR       X2, X1
	PXOR       X6, X5
	PXOR       X9, X8
	PXOR       X11, X10
	PXOR       X12, X3
	PXOR       X13, X7
	PXOR       X14, X0
	PXOR       X15, X4
	MOVOU      X1, 32(DX)
	MOVOU      X5, 48(DX)
	MOVOU      X8, 96(DX)
	MOVOU      X10, 112(DX)
	MOVOU      X3, 160(DX)
	MOVOU      X7, 176(DX)
	MOVOU      X0, 224(DX)
	MOVOU      X4, 240(DX)
	ADDQ       $256, SI
	JMP        chacha_blocks_ssse3_mainloop_cont

chacha_blocks_ssse3_noinput1:
	MOVOU      X5, 0(DX)
	MOVOU      X7, 16(DX)
	MOVOU      X8, 64(DX)
	MOVOU      X10, 80(DX)
	MOVOU      X1, 128(DX)
	MOVOU      X3, 144(DX)
	MOVOU      X0, 192(DX)
	MOVOU      X4, 208(DX)
	MOVO       384(BP), X0
	MOVO       400(BP), X1
	MOVO       416(BP), X2
	MOVO       432(BP), X3
	MOVO       448(BP), X4
	MOVO       464(BP), X5
	MOVO       480(BP), X6
	MOVO       496(BP), X7
	MOVO       X0, X8
	MOVO       X2, X9
	MOVO       X4, X10
	MOVO       X6, X11
	PUNPCKLLQ  X1, X8
	PUNPCKLLQ  X3, X9
	PUNPCKHLQ  X1, X0
	PUNPCKHLQ  X3, X2
	PUNPCKLLQ  X5, X10
	PUNPCKLLQ  X7, X11
	PUNPCKHLQ  X5, X4
	PUNPCKHLQ  X7, X6
	MOVO       X8, X1
	MOVO       X0, X3
	MOVO       X10, X5
	MOVO       X4, X7
	PUNPCKLQDQ X9, X1
	PUNPCKLQDQ X11, X5
	PUNPCKHQDQ X9, X8
	PUNPCKHQDQ X11, X10
	PUNPCKLQDQ X2, X3
	PUNPCKLQDQ X6, X7
	PUNPCKHQDQ X2, X0
	PUNPCKHQDQ X6, X4
	MOVOU      X1, 32(DX)
	MOVOU      X5, 48(DX)
	MOVOU      X8, 96(DX)
	MOVOU      X10, 112(DX)
	MOVOU      X3, 160(DX)
	MOVOU      X7, 176(DX)
	MOVOU      X0, 224(DX)
	MOVOU      X4, 240(DX)

chacha_blocks_ssse3_mainloop_cont:
	ADDQ $256, DX
	SUBQ $256, CX
	CMPQ CX, $256
	JAE  chacha_blocks_ssse3_atleast256
	MOVO 80(BP), X6
	MOVO 96(BP), X7
	MOVO 0(BP), X8
	MOVO 16(BP), X9
	MOVO 32(BP), X10
	MOVO 48(BP), X11
	MOVQ $1, R9

chacha_blocks_ssse3_below256:
	MOVQ R9, X5
	ANDQ CX, CX
	JZ   chacha_blocks_ssse3_done
	CMPQ CX, $64
	JAE  chacha_blocks_ssse3_above63
	MOVQ DX, R9
	ANDQ SI, SI
	JZ   chacha_blocks_ssse3_noinput2
	MOVQ CX, R10
	MOVQ BP, DX
	ADDQ R10, SI
	ADDQ R10, DX
	NEGQ R10

chacha_blocks_ssse3_copyinput:
	MOVB (SI)(R10*1), AX
	MOVB AX, (DX)(R10*1)
	INCQ R10
	JNZ  chacha_blocks_ssse3_copyinput
	MOVQ BP, SI

chacha_blocks_ssse3_noinput2:
	MOVQ BP, DX

chacha_blocks_ssse3_above63:
	MOVO X8, X0
	MOVO X9, X1
	MOVO X10, X2
	MOVO X11, X3

	// MOVQ 64(BP), AX
	MOVQ $20, AX

chacha_blocks_ssse3_mainloop2:
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X6, X3
	PADDD  X3, X2
	PXOR   X2, X1
	MOVO   X1, X4
	PSLLL  $12, X4
	PSRLL  $20, X1
	PXOR   X4, X1
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X7, X3
	PSHUFD $0x93, X0, X0
	PADDD  X3, X2
	PSHUFD $0x4e, X3, X3
	PXOR   X2, X1
	PSHUFD $0x39, X2, X2
	MOVO   X1, X4
	PSLLL  $7, X4
	PSRLL  $25, X1
	PXOR   X4, X1
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X6, X3
	PADDD  X3, X2
	PXOR   X2, X1
	MOVO   X1, X4
	PSLLL  $12, X4
	PSRLL  $20, X1
	PXOR   X4, X1
	PADDD  X1, X0
	PXOR   X0, X3
	PSHUFB X7, X3
	PSHUFD $0x39, X0, X0
	PADDD  X3, X2
	PSHUFD $0x4e, X3, X3
	PXOR   X2, X1
	PSHUFD $0x93, X2, X2
	MOVO   X1, X4
	PSLLL  $7, X4
	PSRLL  $25, X1
	PXOR   X4, X1
	SUBQ   $2, AX
	JNZ    chacha_blocks_ssse3_mainloop2
	PADDD  X8, X0
	PADDD  X9, X1
	PADDD  X10, X2
	PADDD  X11, X3
	ANDQ   SI, SI
	JZ     chacha_blocks_ssse3_noinput3
	MOVOU  0(SI), X12
	MOVOU  16(SI), X13
	MOVOU  32(SI), X14
	MOVOU  48(SI), X15
	PXOR   X12, X0
	PXOR   X13, X1
	PXOR   X14, X2
	PXOR   X15, X3
	ADDQ   $64, SI

chacha_blocks_ssse3_noinput3:
	MOVOU X0, 0(DX)
	MOVOU X1, 16(DX)
	MOVOU X2, 32(DX)
	MOVOU X3, 48(DX)
	PADDQ X5, X11
	CMPQ  CX, $64
	JBE   chacha_blocks_ssse3_mainloop2_finishup
	ADDQ  $64, DX
	SUBQ  $64, CX
	JMP   chacha_blocks_ssse3_below256

chacha_blocks_ssse3_mainloop2_finishup:
	CMPQ CX, $64
	JE   chacha_blocks_ssse3_done
	ADDQ CX, R9
	ADDQ CX, DX
	NEGQ CX

chacha_blocks_ssse3_copyoutput:
	MOVB (DX)(CX*1), AX
	MOVB AX, (R9)(CX*1)
	INCQ CX
	JNZ  chacha_blocks_ssse3_copyoutput

chacha_blocks_ssse3_done:
	MOVOU X11, 32(DI)

	RET
