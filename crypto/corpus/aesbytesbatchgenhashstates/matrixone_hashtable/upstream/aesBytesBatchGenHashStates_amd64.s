// Copyright 2021 Matrix Origin
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

#include "textflag.h"

DATA CryptedPi<>+0x00(SB)/8, $0x822233b93c11087c
DATA CryptedPi<>+0x08(SB)/8, $0xd2b32f4adde873da
DATA CryptedPi<>+0x10(SB)/8, $0xae9c2fc7dd17bcdb
DATA CryptedPi<>+0x18(SB)/8, $0x859110441a1569fc
DATA CryptedPi<>+0x20(SB)/8, $0x47087d794fffb5c9
DATA CryptedPi<>+0x28(SB)/8, $0xb7b6c8f565414445
DATA CryptedPi<>+0x30(SB)/8, $0xfd260edabb308f8d
DATA CryptedPi<>+0x38(SB)/8, $0x3ddefc67bc565a13
DATA CryptedPi<>+0x40(SB)/8, $0xe4c1d50223544f10
DATA CryptedPi<>+0x48(SB)/8, $0xaf40e05725c3192b
DATA CryptedPi<>+0x50(SB)/8, $0x281d8ab9a16382e9
DATA CryptedPi<>+0x58(SB)/8, $0xddc10c903b63a6cf
DATA CryptedPi<>+0x60(SB)/8, $0x852d3ad603e8df72
DATA CryptedPi<>+0x68(SB)/8, $0xa6642b57d1011deb
DATA CryptedPi<>+0x70(SB)/8, $0x5063d25a1cb7b6b9
DATA CryptedPi<>+0x78(SB)/8, $0xb2623e6241e8e46e
GLOBL CryptedPi<>(SB), (NOPTR+RODATA), $0x80

// func aesBytesBatchGenHashStates(data *[]byte, states *[3]uint64, length int)
// Requires: AES
TEXT ·aesBytesBatchGenHashStates(SB), NOSPLIT, $0-24
	MOVQ data+0(FP), SI
	MOVQ states+8(FP), DI
	MOVQ length+16(FP), CX

	VMOVDQU CryptedPi<>+0x00(SB), X0
	VMOVDQU CryptedPi<>+0x10(SB), X1
	VMOVDQU CryptedPi<>+0x20(SB), X2
	VMOVDQU CryptedPi<>+0x30(SB), X3
	VMOVDQU CryptedPi<>+0x40(SB), X4
	VMOVDQU CryptedPi<>+0x50(SB), X5
	VMOVDQU CryptedPi<>+0x60(SB), X6
	VMOVDQU CryptedPi<>+0x70(SB), X7

loop:
	MOVQ (SI), AX
	MOVQ 8(SI), DX
	MOVQ DX, BX

	ADDQ AX, DX
	SUBQ $0x40, DX

	VMOVDQU X0, X8
	VMOVDQU X1, X9
	VMOVDQU X2, X10
	VMOVDQU X3, X11
	VMOVDQU X4, X12
	VMOVDQU X5, X13
	VMOVDQU X6, X14
	VMOVDQU X7, X15

innerLoop:
	CMPQ AX, DX
	JGE  tail

	VAESENC 0x00(AX), X8, X8
	VAESENC 0x00(AX), X12, X12
	VAESENC 0x10(AX), X9, X9
	VAESENC 0x10(AX), X13, X13
	VAESENC 0x20(AX), X10, X10
	VAESENC 0x20(AX), X14, X14
	VAESENC 0x30(AX), X11, X11
	VAESENC 0x30(AX), X15, X15

	ADDQ $0x40, AX
	JMP  innerLoop

tail:
	ADDQ $0x30, DX
	CMPQ AX, DX
	JGE  done

	VAESENC (AX), X8, X8
	VAESENC (AX), X12, X12

	ADDQ $0x10, AX
	CMPQ AX, DX
	JGE  done

	VAESENC (AX), X9, X9
	VAESENC (AX), X13, X13

	ADDQ $0x10, AX
	CMPQ AX, DX
	JGE  done

	VAESENC (AX), X10, X10
	VAESENC (AX), X14, X14

done:
	VAESENC (DX), X11, X11
	VAESENC (DX), X15, X15

	VAESENC X9, X8, X8
	VAESENC X10, X11, X11
	VAESENC X8, X11, X11

	VAESENC X11, X11, X11
	VAESENC X11, X11, X11
	VAESENC X11, X11, X11

	VAESENC X14, X13, X13
	VAESENC X15, X12, X12
	VAESENC X13, X12, X12

	VPSHUFD $0x4e, X11, X8
	VPXOR   X8, X11, X11
	VMOVQ   X11, R8
	XORQ    BX, R8

	MOVQ    R8, (DI)
	VMOVDQU X12, 8(DI)

	ADDQ $24, SI
	ADDQ $24, DI
	DECQ CX
	JNZ  loop

	RET
