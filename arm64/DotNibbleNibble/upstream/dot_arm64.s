// Copyright © 2016 - 2026 Weaviate B.V. All rights reserved. BSD-3-Clause,
// see github.com/weaviate/weaviate, file
// adapters/repos/db/vector/hnsw/distancer/asm/dot_byte_nibble_arm64.s, dotNibbleNibbleUDOTAsm

#include "textflag.h"

// func Dot(a, b *byte, n int) uint32
TEXT ·Dot(SB), NOSPLIT, $0-28
    MOVD a+0(FP), R0
    MOVD b+8(FP), R1
    MOVD n+16(FP), R2
    WORD $0x4F00E5FC           // MOVI V28.16B, $0x0F
    VEOR V0.B16, V0.B16, V0.B16
    VEOR V1.B16, V1.B16, V1.B16
    VEOR V2.B16, V2.B16, V2.B16
    VEOR V3.B16, V3.B16, V3.B16
    MOVD $0, R7
    LSR $5, R2, R4
    CBZ R4, nnu_tail16

nnu_loop32:
    VLD1.P 32(R0), [V4.B16, V5.B16]
    VLD1.P 32(R1), [V18.B16, V19.B16]
    WORD $0x4E3C1C86           // AND V6.16B, V4.16B, V28.16B   // lo(a)
    WORD $0x4E3C1CA7           // AND V7.16B, V5.16B, V28.16B
    WORD $0x6F0C0490           // USHR V16.16B, V4.16B, #4      // hi(a)
    WORD $0x6F0C04B1           // USHR V17.16B, V5.16B, #4
    WORD $0x4E3C1E56           // AND V22.16B, V18.16B, V28.16B // lo(b)
    WORD $0x4E3C1E77           // AND V23.16B, V19.16B, V28.16B
    WORD $0x6F0C0658           // USHR V24.16B, V18.16B, #4     // hi(b)
    WORD $0x6F0C0679           // USHR V25.16B, V19.16B, #4
    WORD $0x6E9694C0           // UDOT V0.4S, V6.16B, V22.16B
    WORD $0x6E9794E1           // UDOT V1.4S, V7.16B, V23.16B
    WORD $0x6E989602           // UDOT V2.4S, V16.16B, V24.16B
    WORD $0x6E999623           // UDOT V3.4S, V17.16B, V25.16B
    SUB $1, R4
    CBNZ R4, nnu_loop32

nnu_tail16:
    TBZ $4, R2, nnu_scalar_check
    VLD1.P 16(R0), [V4.B16]
    VLD1.P 16(R1), [V18.B16]
    WORD $0x4E3C1C86           // AND V6.16B, V4.16B, V28.16B
    WORD $0x6F0C0490           // USHR V16.16B, V4.16B, #4
    WORD $0x4E3C1E56           // AND V22.16B, V18.16B, V28.16B
    WORD $0x6F0C0658           // USHR V24.16B, V18.16B, #4
    WORD $0x6E9694C0           // UDOT V0.4S, V6.16B, V22.16B
    WORD $0x6E989602           // UDOT V2.4S, V16.16B, V24.16B

nnu_scalar_check:
    AND $15, R2, R5
    CBZ R5, nnu_reduce

nnu_scalar:
    MOVBU.P 1(R0), R8
    MOVBU.P 1(R1), R9
    AND $0x0F, R8, R10
    AND $0x0F, R9, R11
    MUL R10, R11, R11
    ADD R11, R7
    LSR $4, R8, R10
    LSR $4, R9, R11
    MUL R10, R11, R11
    ADD R11, R7
    SUB $1, R5
    CBNZ R5, nnu_scalar

nnu_reduce:
    WORD $0x4EA18400           // ADD V0.4S, V0.4S, V1.4S
    WORD $0x4EA38442           // ADD V2.4S, V2.4S, V3.4S
    WORD $0x4EA28400           // ADD V0.4S, V0.4S, V2.4S
    WORD $0x4EB1B800           // ADDV S0, V0.4S
    WORD $0x1E260006           // FMOV W6, S0
    ADD R6, R7
    MOVW R7, ret+24(FP)
    RET
