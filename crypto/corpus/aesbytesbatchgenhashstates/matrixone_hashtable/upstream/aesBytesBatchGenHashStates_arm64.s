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
	MOVD data+0(FP), R0
	MOVD states+8(FP), R1
	MOVD length+16(FP), R2

	MOVD $CryptedPi<>(SB), R3
	VLD1.P 64(R3), [V0.B16, V1.B16, V2.B16, V3.B16]
	VLD1 (R3), [V4.B16, V5.B16, V6.B16, V7.B16]
	VEOR V31.B16, V31.B16, V31.B16

loop:
	LDP.P 24(R0), (R4, R5)
	MOVD  R5, R6

	ADD R4, R5
	SUB $0x40, R5

	VMOV V0.B16, V8.B16
	VMOV V1.B16, V9.B16
	VMOV V2.B16, V10.B16
	VMOV V3.B16, V11.B16
	VMOV V4.B16, V12.B16
	VMOV V5.B16, V13.B16
	VMOV V6.B16, V14.B16
	VMOV V7.B16, V15.B16

innerLoop:
	CMP R4, R5
	BLE tail

	VLD1.P 0x40(R4), [V16.B16, V17.B16, V18.B16, V19.B16]

	AESE  V31.B16, V8.B16
	AESMC V8.B16, V8.B16
	VEOR  V16.B16, V8.B16, V8.B16

	AESE  V31.B16, V12.B16
	AESMC V12.B16, V12.B16
	VEOR  V16.B16, V12.B16, V12.B16

	AESE  V31.B16, V9.B16
	AESMC V9.B16, V9.B16
	VEOR  V17.B16, V9.B16, V9.B16

	AESE  V31.B16, V13.B16
	AESMC V13.B16, V13.B16
	VEOR  V17.B16, V13.B16, V13.B16

	AESE  V31.B16, V10.B16
	AESMC V10.B16, V10.B16
	VEOR  V18.B16, V10.B16, V10.B16

	AESE  V31.B16, V14.B16
	AESMC V14.B16, V14.B16
	VEOR  V18.B16, V14.B16, V14.B16

	AESE  V31.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V19.B16, V11.B16, V11.B16

	AESE  V31.B16, V15.B16
	AESMC V15.B16, V15.B16
	VEOR  V19.B16, V15.B16, V15.B16

	JMP innerLoop

tail:
	ADD $0x30, R5
	CMP R4, R5
	BLE done

	VLD1.P 0x10(R4), [V16.B16]

	AESE  V31.B16, V8.B16
	AESMC V8.B16, V8.B16
	VEOR  V16.B16, V8.B16, V8.B16

	AESE  V31.B16, V12.B16
	AESMC V12.B16, V12.B16
	VEOR  V16.B16, V12.B16, V12.B16

	CMP R4, R5
	BLE done

	VLD1.P 0x10(R4), [V17.B16]

	AESE  V31.B16, V9.B16
	AESMC V9.B16, V9.B16
	VEOR  V17.B16, V9.B16, V9.B16

	AESE  V31.B16, V13.B16
	AESMC V13.B16, V13.B16
	VEOR  V17.B16, V13.B16, V13.B16

	CMP R4, R5
	BLE done

	VLD1 (R4), [V18.B16]

	AESE  V31.B16, V10.B16
	AESMC V10.B16, V10.B16
	VEOR  V18.B16, V10.B16, V10.B16

	AESE  V31.B16, V14.B16
	AESMC V14.B16, V14.B16
	VEOR  V18.B16, V14.B16, V14.B16

done:
	VLD1  (R5), [V19.B16]

	AESE  V31.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V19.B16, V11.B16, V11.B16

	AESE  V31.B16, V15.B16
	AESMC V15.B16, V15.B16
	VEOR  V19.B16, V15.B16, V15.B16

	AESE  V31.B16, V8.B16
	AESMC V8.B16, V8.B16
	VEOR  V9.B16, V8.B16, V8.B16

	AESE  V31.B16, V11.B16
	AESMC V11.B16, V11.B16

	AESE  V10.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V8.B16, V11.B16, V9.B16

	AESE  V8.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V9.B16, V11.B16, V10.B16

	AESE  V9.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V10.B16, V11.B16, V8.B16

	AESE  V10.B16, V11.B16
	AESMC V11.B16, V11.B16
	VEOR  V8.B16, V11.B16, V11.B16

	AESE  V31.B16, V12.B16
	AESMC V12.B16, V12.B16

	AESE  V31.B16, V13.B16
	AESMC V13.B16, V13.B16
	VEOR  V14.B16, V13.B16, V13.B16

	AESE  V15.B16, V12.B16
	AESMC V12.B16, V12.B16
	VEOR  V13.B16, V12.B16, V12.B16

	VMOV V11.D[0], R7
	VMOV V11.D[1], R8
	EOR  R8, R7
	EOR  R6, R7

	MOVD.P R7, 8(R1)
	VST1.P [V12.B16], 16(R1)

	SUBS $1, R2
	BNE  loop

	RET
