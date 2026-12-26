// Copyright 2026 The Erigon Authors
// This file is part of Erigon.
//
// Erigon is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Erigon is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with Erigon. If not, see <http://www.gnu.org/licenses/>.

#include "textflag.h"

DATA hexDigits<>+0(SB)/8, $"01234567"
DATA hexDigits<>+8(SB)/8, $"89abcdef"
GLOBL hexDigits<>(SB), RODATA|NOPTR, $16

// The 128-byte frames keep the stack check; see hex_amd64.s.

// func encodeBlocks(dst, src *byte, blocks int)
TEXT ·encodeBlocks(SB), 0, $128-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD blocks+16(FP), R2
	MOVD $hexDigits<>(SB), R3
	VLD1 (R3), [V4.B16]
	VMOVI $15, V5.B16

loop:
	VLD1.P 16(R1), [V0.B16]
	VUSHR $4, V0.B16, V1.B16
	VAND V5.B16, V0.B16, V0.B16
	VTBL V1.B16, [V4.B16], V1.B16
	VTBL V0.B16, [V4.B16], V0.B16
	VZIP1 V0.B16, V1.B16, V2.B16
	VZIP2 V0.B16, V1.B16, V3.B16
	VST1.P [V2.B16, V3.B16], 32(R0)
	SUBS $1, R2, R2
	BNE loop
	RET
