// Copyright 2024 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

#include "textflag.h"
#define T0 0x79cc4519
#define T1 0xf3988a32
#define T2 0xe7311465
#define T3 0xce6228cb
#define T4 0x9cc45197
#define T5 0x3988a32f
#define T6 0x7311465e
#define T7 0xe6228cbc

#define T8 0xcc451979
#define T9 0x988a32f3
#define T10 0x311465e7
#define T11 0x6228cbce
#define T12 0xc451979c
#define T13 0x88a32f39
#define T14 0x11465e73
#define T15 0x228cbce6

#define T16 0x9d8a7a87
#define T17 0x3b14f50f
#define T18 0x7629ea1e
#define T19 0xec53d43c
#define T20 0xd8a7a879
#define T21 0xb14f50f3
#define T22 0x629ea1e7
#define T23 0xc53d43ce

#define T24 0x8a7a879d
#define T25 0x14f50f3b
#define T26 0x29ea1e76
#define T27 0x53d43cec
#define T28 0xa7a879d8
#define T29 0x4f50f3b1
#define T30 0x9ea1e762
#define T31 0x3d43cec5

#define T32 0x7a879d8a
#define T33 0xf50f3b14
#define T34 0xea1e7629
#define T35 0xd43cec53
#define T36 0xa879d8a7
#define T37 0x50f3b14f
#define T38 0xa1e7629e
#define T39 0x43cec53d

#define T40 0x879d8a7a
#define T41 0xf3b14f5
#define T42 0x1e7629ea
#define T43 0x3cec53d4
#define T44 0x79d8a7a8
#define T45 0xf3b14f50
#define T46 0xe7629ea1
#define T47 0xcec53d43

#define T48 0x9d8a7a87
#define T49 0x3b14f50f
#define T50 0x7629ea1e
#define T51 0xec53d43c
#define T52 0xd8a7a879
#define T53 0xb14f50f3
#define T54 0x629ea1e7
#define T55 0xc53d43ce

#define T56 0x8a7a879d
#define T57 0x14f50f3b
#define T58 0x29ea1e76
#define T59 0x53d43cec
#define T60 0xa7a879d8
#define T61 0x4f50f3b1
#define T62 0x9ea1e762
#define T63 0x3d43cec5

#define a V0
#define e V1
#define b V2
#define f V3
#define c V4
#define g V5
#define d V6
#define h V7
#define digPtr R0

#undef digPtr
#undef a
#undef b
#undef c
#undef d
#undef e
#undef f
#undef g
#undef h

#define a V0
#define b V1
#define c V2
#define d V3
#define e V4
#define f V5
#define g V6
#define h V7
// func copyResultsBy4(dig *uint32, dst *byte)
TEXT ·copyResultsBy4(SB),NOSPLIT,$0
#define digPtr R0
#define dstPtr R1
	MOVD	dig+0(FP), digPtr
	MOVD	dst+8(FP), dstPtr

	// load state
	VLD1.P 64(digPtr), [a.S4, b.S4, c.S4, d.S4]
	VLD1 (digPtr), [e.S4, f.S4, g.S4, h.S4]

	VREV32 a.B16, a.B16
	VREV32 b.B16, b.B16
	VREV32 c.B16, c.B16
	VREV32 d.B16, d.B16
	VREV32 e.B16, e.B16
	VREV32 f.B16, f.B16
	VREV32 g.B16, g.B16
	VREV32 h.B16, h.B16

	VST1.P [a.B16, b.B16, c.B16, d.B16], 64(dstPtr)
	VST1 [e.B16, f.B16, g.B16, h.B16], (dstPtr)

	RET
