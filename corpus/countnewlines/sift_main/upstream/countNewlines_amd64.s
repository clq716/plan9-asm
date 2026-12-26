// sift
// Copyright (C) 2014-2016 Sven Taute
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, version 3 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

#include "textflag.h"

// func countNewlines(input []byte, length int) int
TEXT ·countNewlines(SB),NOSPLIT,$0-40
	MOVQ input+0(FP), SI
	MOVQ length+24(FP), CX

	XORQ AX, AX
	CMPQ CX, $16
	JL small

	// X0 = 16 x 0x00
	// X1 = 16 x 0x01
	// X2 = 16 x '\n'
	// X3 = input buffer

	PXOR X0, X0

	MOVQ $0x0101010101010101, DX
	MOVQ DX, X1
	PUNPCKLQDQ X1, X1

	MOVQ $0x0a0a0a0a0a0a0a0a, DX
	MOVQ DX, X2
	PUNPCKLQDQ X2, X2

	PXOR X6, X6

	CMPQ CX, $128*16
	JL bigloop

hugeloop:
	MOVQ $128, BX
	PXOR X4, X4

hugeloop_inner:
	MOVOU (SI), X3
	PCMPEQB X2, X3
	PAND X1, X3
	PADDD X3, X4
	ADDQ $16, SI
	DECQ BX
	JNZ hugeloop_inner

	PSADBW X0, X4
	PADDQ X4, X6

	SUBQ $128*16, CX
	CMPQ CX, $128*16
	JGE hugeloop

bigloop:
	CMPQ CX, $16
	JL finish
	MOVOU (SI), X3
	PCMPEQB X2, X3
	PAND X1, X3
	PSADBW X0, X3
	PADDQ X3, X6
	SUBQ $16, CX
	ADDQ $16, SI
	JMP bigloop

finish:
	PXOR X7, X7
	MOVHLPS X6, X7
	PADDQ X6, X7
	MOVQ X7, AX

small:
	TESTQ CX, CX
	JZ done
	CMPB (SI), $'\n'
	JNE nonewline
	INCQ AX
nonewline:
	INCQ SI
	DECQ CX
	JMP small

done:
	MOVQ AX, ret+32(FP)
	RET
