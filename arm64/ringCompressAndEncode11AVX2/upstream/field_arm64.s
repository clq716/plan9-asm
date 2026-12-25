// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.
//
// mlkem/field_arm64.s of github.com/emmansun/gmsm, ringCompressAndEncode11NEON

#include "textflag.h"

TEXT ·RingCompressAndEncode11NEON(SB), NOSPLIT, $0-32
	MOVD out_base+0(FP), R0
	MOVD f+24(FP), R1

	MOVD $1290168, R24
	VDUP R24, V1.S4
	MOVD $1664, R24
	VDUP R24, V2.S4
	MOVD $0xFFFF, R24
	VDUP R24, V3.S4
	MOVD $0x7FF, R24
	VDUP R24, V4.S4
	MOVD $32, R2

compress_encode11_neon_loop:
	VLD1.P 16(R1), [V0.H8]

	// Split 8xuint16 coefficients into even/odd 32-bit lanes.
	VAND V3.B16, V0.B16, V20.B16
	VUSHR $16, V0.S4, V21.S4
	VAND V3.B16, V21.B16, V21.B16

	// even lanes: c0,c2,c4,c6
	VSHL $11, V20.S4, V20.S4
	VADD V2.S4, V20.S4, V20.S4
	WORD $0x2EA1C296 // VUMULL  V1.S2, V20.S2, V22.D2
	WORD $0x6EA1C297 // VUMULL2 V1.S4, V20.S4, V23.D2
	VUSHR $32, V22.D2, V22.D2
	VUSHR $32, V23.D2, V23.D2

	// odd lanes: c1,c3,c5,c7
	VSHL $11, V21.S4, V21.S4
	VADD V2.S4, V21.S4, V21.S4
	WORD $0x2EA1C2B8 // VUMULL  V1.S2, V21.S2, V24.D2
	WORD $0x6EA1C2B9 // VUMULL2 V1.S4, V21.S4, V25.D2
	VUSHR $32, V24.D2, V24.D2
	VUSHR $32, V25.D2, V25.D2
	VAND V4.B16, V22.B16, V22.B16
	VAND V4.B16, V23.B16, V23.B16
	VAND V4.B16, V24.B16, V24.B16
	VAND V4.B16, V25.B16, V25.B16

	// Reorder to c0..c7 for ByteEncode_11 packing.
	VMOV V22.D[0], R10
	VMOV V24.D[0], R11
	VMOV V22.D[1], R12
	VMOV V24.D[1], R13
	VMOV V23.D[0], R14
	VMOV V25.D[0], R15
	VMOV V23.D[1], R16
	VMOV V25.D[1], R17

	ORR R11<<11, R10, R21
	ORR R12<<22, R21, R21
	ORR R13<<33, R21, R21

	ORR R15<<11, R14, R23
	ORR R16<<22, R23, R23
	ORR R17<<33, R23, R23

	MOVW R21, (R0)
	LSR $32, R21, R22
	MOVB R22, 4(R0)

	LSR $40, R21, R22
	ORR R23<<4, R22, R22
	MOVB R22, 5(R0)

	LSR $4, R23, R22
	MOVW R22, 6(R0)
	LSR $36, R23, R22
	MOVB R22, 10(R0)
	ADD $11, R0

	SUB $1, R2, R2
	CBNZ R2, compress_encode11_neon_loop

	RET
