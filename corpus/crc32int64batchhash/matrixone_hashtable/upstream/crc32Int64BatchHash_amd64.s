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

// func crc32Int64BatchHash(data *uint64, hashes *uint64, length int)
// Requires: SSE4.2
TEXT ·crc32Int64BatchHash(SB), NOSPLIT, $0-24
	MOVQ data+0(FP), SI
	MOVQ hashes+8(FP), DI
	MOVQ length+16(FP), CX

loop:
	SUBQ $8, CX
	JL   tail

	VMOVDQU (SI), Y0
	VMOVDQU Y0, (DI)
	VMOVDQU 0x20(SI), Y1
	VMOVDQU Y1, 0x20(DI)

	MOVQ $-1, R8
	MOVQ $-1, R9
	MOVQ $-1, R10
	MOVQ $-1, R11
	MOVQ $-1, R12
	MOVQ $-1, R13
	MOVQ $-1, R14
	MOVQ $-1, R15

	CRC32Q 0x00(SI), R8
	CRC32Q 0x08(SI), R9
	CRC32Q 0x10(SI), R10
	CRC32Q 0x18(SI), R11
	CRC32Q 0x20(SI), R12
	CRC32Q 0x28(SI), R13
	CRC32Q 0x30(SI), R14
	CRC32Q 0x38(SI), R15

	MOVL R8, 0x00(DI)
	MOVL R9, 0x08(DI)
	MOVL R10, 0x10(DI)
	MOVL R11, 0x18(DI)
	MOVL R12, 0x20(DI)
	MOVL R13, 0x28(DI)
	MOVL R14, 0x30(DI)
	MOVL R15, 0x38(DI)

	ADDQ $0x40, SI
	ADDQ $0x40, DI
	JMP  loop

tail:
	ADDQ $8, CX
	JE   done

tailLoop:
	MOVQ   $-1, R8
	MOVQ   (SI), R9
	MOVQ   R9, (DI)
	CRC32Q (SI), R8
	MOVL   R8, (DI)

	ADDQ $0x08, SI
	ADDQ $0x08, DI
	LOOP tailLoop

done:
	RET
