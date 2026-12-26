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

// func aesInt320BatchGenHashStates(data *[5]uint64, states *[3]uint64, length int)
// Requires: AES
TEXT ·aesInt320BatchGenHashStates(SB), NOSPLIT, $0-24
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
	VAESENC 0x00(SI), X0, X8
	VAESENC 0x00(SI), X4, X11
	VAESENC 0x10(SI), X1, X9
	VAESENC 0x10(SI), X5, X12
	VAESENC 0x18(SI), X3, X10
	VAESENC 0x18(SI), X6, X13
	VAESENC X10, X8, X8
	VAESENC X2, X9, X9
	VAESENC X9, X8, X8
	VAESENC X8, X8, X8
	VAESENC X8, X8, X8
	VPSHUFD $0x4e, X8, X9
	VPXOR   X9, X8, X8
	VAESENC X12, X11, X11
	VAESENC X7, X13, X13
	VAESENC X13, X11, X11
	VMOVQ   X8, 0x00(DI)
	VMOVDQU X11, 0x08(DI)

	ADDQ $0x28, SI
	ADDQ $0x18, DI
	LOOP loop

done:
	RET
