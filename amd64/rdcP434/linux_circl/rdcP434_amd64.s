// +build amd64,!purego

#include "textflag.h"

// Redefine P434p1Zeros
#define P434_P1_ZEROS 3

// Performs schoolbook multiplication of 128-bit with 256-bit
// number. Uses MULX, ADOX, ADCX instruction.
//
// Uses registers: DX,AX
// Calculates:
//   (I0,I1) x [M1][0,1,2,3] = (T0,T1,T2,T3,T4,T5)
//   |-128-| x |--- 256 ---| = |------ 384 ------|
// Assuming the first digit multiplication was already performed.
#define MULX128x256(I1, M1, T1, T2, T3, T4, T5)    \
    MOVQ    M1+ 8(SB), AX       \
    MULXQ   AX, T4, T2          \
    XORQ    AX, AX              \
    MOVQ    M1+16(SB), AX       \
    MULXQ   AX, T5, T3          \
    ADOXQ   T4, T1              \ // T1: interm1
    ADOXQ   T5, T2              \ // T2: interm2
    MOVQ    M1+24(SB), AX       \
    MULXQ   AX, T5, T4          \
    ADOXQ   T5, T3              \ // T3: interm3
    MOVL    $0, AX              \
    ADOXQ   AX, T4              \ // T4: interm4
    \
    XORQ    AX, AX              \
    MOVQ    I1, DX              \
    MOVQ    M1+ 0(SB), AX       \
    MULXQ   AX, T5, I1          \ // T0 <- C0
    ADCXQ   T5, T1              \
    ADCXQ   I1, T2              \ // T1 <- C1
    MOVQ    M1+ 8(SB), AX       \
    MULXQ   AX, I1, T5          \
    ADCXQ   T5, T3              \
    ADOXQ   I1, T2              \ // T2 <- C2
    MOVQ    M1+16(SB), AX       \
    MULXQ   AX, I1, T5          \
    ADCXQ   T5, T4              \
    ADOXQ   I1, T3              \ // T3 <- C3
    MOVQ    M1+24(SB), AX       \
    MULXQ   AX, I1, T5          \
    MOVL    $0, AX              \
    ADCXQ   AX, T5              \
    ADOXQ   I1, T4              \ // T4 <- C4
    ADOXQ   AX, T5                // T5 <- C5

// Performs schoolbook multiplication of 64-bit with 256-bit
// number. Uses MULX and ADOX instructions.
//
// Uses registers: DX,AX
// Calculates:
//   (I0) x [M1][0,1,2,3] = (T0,T1,T2,T3,T4)
//   |64| x |--- 256 ---| = |----- 320 ----|
// Assuming the first digit multiplication was already performed.
#define MULX64x256(M1, T1, T2, T3, T4, T5) \
    MOVQ    M1+ 8(SB), AX       \
    MULXQ   AX, T4, T2          \
    XORQ    AX, AX              \
    MOVQ    M1+16(SB), AX       \
    MULXQ   AX, T5, T3          \
    ADOXQ   T4, T1              \ // T1 <- C1
    ADOXQ   T5, T2              \ // T2 <- C2
    MOVQ    M1+24(SB), AX       \
    MULXQ   AX, T5, T4          \
    ADOXQ   T5, T3              \ // T3 <- C3
    MOVL    $0, AX              \
    ADOXQ   AX, T4                // T4 <- C4

// Performs schoolbook multiplication of 64-bit with 256-bit
// number.
//
// Uses registers: DX, AX
#define MUL64x256(IDX,M0,M1,C0,C1,C2,C3,C4,T0) \
    MOVQ   (IDX)(M0), T0 \
    \
    XORQ   C2, C2        \
    MOVQ   M1+0(SB), AX  \
    MULQ   T0            \
    MOVQ   AX, C0        \
    MOVQ   DX, C1        \
    \
    XORQ   C3, C3        \
    MOVQ   M1+8(SB), AX  \
    MULQ   T0            \
    ADDQ   AX, C1        \
    ADCQ   DX, C2        \
    \
    XORQ   C4, C4        \
    MOVQ   M1+16(SB), AX \
    MULQ   T0            \
    ADDQ   AX, C2        \
    ADCQ   DX, C3        \
    \
    MOVQ   M1+24(SB), AX \
    MULQ   T0            \
    ADDQ   AX, C3        \
    ADCQ   DX, C4

// Performs schoolbook multiplication of 128-bit with 256-bit
// number. Destroys RAX and RDX
//
// Uses registers: DX, AX
#define MUL128x256(IDX,M0,M1,C0,C1,C2,C3,C4,C5,T0,T1) \
    \ // A0 x B0
    MOVQ   (IDX+0)(M0), T0 \
    MOVQ   M1+0(SB), AX    \
    MULQ   T0              \
    XORQ   C2, C2          \
    MOVQ   AX, C0          \
    MOVQ   DX, C1          \
    \ // A0 x B1
    MOVQ   M1+8(SB), AX    \
    MULQ   T0              \
    XORQ   C3, C3          \
    ADDQ   AX, C1          \
    ADCQ   DX, C2          \
    \ // A1 x B0
    MOVQ   (IDX+8)(M0), T1 \
    MOVQ   M1+0(SB), AX    \
    MULQ   T1              \
    ADDQ   AX, C1          \
    ADCQ   DX, C2          \
    ADCQ   $0, C3          \
    \ // A0 x B2
    XORQ   C4, C4          \
    MOVQ   M1+16(SB), AX   \
    MULQ   T0              \
    ADDQ   AX, C2          \
    ADCQ   DX, C3          \
    ADCQ   $0, C4          \
    \ // A1 x B1
    MOVQ   M1+8(SB), AX    \
    MULQ   T1              \
    ADDQ   AX, C2          \
    ADCQ   DX, C3          \
    ADCQ   $0, C4          \
    \ // A0 x B3
    MOVQ   M1+24(SB), AX   \
    MULQ   T0              \
    XORQ   C5, C5          \
    ADDQ   AX, C3          \
    ADCQ   DX, C4          \
    ADCQ   $0, C5          \
    \ // A1 x B2
    MOVQ   M1+16(SB), AX   \
    MULQ   T1              \
    ADDQ   AX, C3          \
    ADCQ   DX, C4          \
    ADCQ   $0, C5          \
    \ // A1 x B3
    MOVQ   M1+24(SB), AX   \
    MULQ   T1              \
    ADDQ   AX, C4          \
    ADCQ   DX, C5

//  Montgomery reduction
//  Based on method described in Faz-Hernandez et al. https://eprint.iacr.org/2017/1015
#define REDC_MULX(P1, MUL01, MUL23, MUL45, MUL67) \
    MOVQ 0x0(DI), DX        \
    MOVQ 0x8(DI), R14       \
    MOVQ  P1, AX            \
    MULXQ AX, R8, R9        \
    MUL01                   \
    MOVQ 0x10(DI), DX       \
    MOVQ 0x48(DI), CX       \
    ADDQ   0x18(DI), R8     \
    ADCQ   0x20(DI), R9     \
    ADCQ   0x28(DI), R10    \
    ADCQ   0x30(DI), R11    \
    ADCQ   0x38(DI), R12    \
    ADCQ   0x40(DI), R13    \
    ADCQ   $0, CX           \
    MOVQ  P1, AX            \
    MULXQ AX, BX, BP        \
    MOVQ   R9,   0x0(SI)    \
    MOVQ   R10,  0x8(SI)    \
    MOVQ   R11, 0x10(SI)    \
    MOVQ   R12, 0x18(SI)    \
    MOVQ   R13, 0x20(SI)    \
    MOVQ   CX,  0x28(SI)    \
    MOVQ   0x50(DI), R9     \
    MOVQ   0x58(DI), R10    \
    MOVQ   0x60(DI), R11    \
    MOVQ   0x68(DI), DI     \
    ADCQ   $0, R9           \
    ADCQ   $0, R10          \
    ADCQ   $0, R11          \
    ADCQ   $0, DI           \
    MUL23                   \
    MOVQ 0x0(SI), DX        \
    ADDQ   0x08(SI), BX     \
    ADCQ   0x10(SI), BP     \
    ADCQ   0x18(SI), R12    \
    ADCQ   0x20(SI), R13    \
    ADCQ   0x28(SI), R14    \
    MOVQ   R14, 0x18(SI)    \
    MOVQ   CX, R14          \
    MOVQ   $0, CX           \
    ADCQ   R9, R14          \
    ADCQ   R10, CX          \
    MOVQ  P1, AX            \
    MULXQ AX, R8, R9        \
    MOVQ   BP, 0x0(SI)      \
    MOVQ   R12, 0x8(SI)     \
    MOVQ   R13, 0x10(SI)    \
    ADCQ   $0, R11          \
    ADCQ   $0, DI           \
    MUL45                   \
    MOVQ 0x0(SI), DX        \
    ADDQ   0x8(SI), R8      \
    ADCQ   0x10(SI), R9     \
    ADCQ   0x18(SI), R10    \
    ADCQ   R14, BP          \
    ADCQ   CX, R12          \
    ADCQ   R11, R13         \
    ADCQ   $0, DI           \
    MOVQ  P1, AX            \
    MULXQ AX, R14, BX       \
    MOVQ   R8,   0x0(SI)    \
    MOVQ   R9,   0x8(SI)    \
    MUL67                   \
    ADDQ   R10, R14         \
    ADCQ   BP, BX           \
    ADCQ   R12, R8          \
    ADCQ   R13, R9          \
    ADCQ   DI, R11          \
    MOVQ   R14, 0x10(SI)    \
    MOVQ   BX, 0x18(SI)     \
    MOVQ   R8, 0x20(SI)     \
    MOVQ   R9, 0x28(SI)     \
    MOVQ   R11, 0x30(SI)

#define REDC_MULQ(MUL01, MUL23, MUL45, MUL67) \
    MUL01                   \
    XORQ   CX, CX           \
    ADDQ   0x18(DI), R8     \
    ADCQ   0x20(DI), R9     \
    ADCQ   0x28(DI), R10    \
    ADCQ   0x30(DI), R11    \
    ADCQ   0x38(DI), R12    \
    ADCQ   0x40(DI), R13    \
    ADCQ   0x48(DI), CX     \
    MOVQ   R8, 0x18(DI)     \
    MOVQ   R9, 0x20(DI)     \
    MOVQ   R10, 0x28(DI)    \
    MOVQ   R11, 0x30(DI)    \
    MOVQ   R12, 0x38(DI)    \
    MOVQ   R13, 0x40(DI)    \
    MOVQ   CX, 0x48(DI)     \
    MOVQ   0x50(DI), R8     \
    MOVQ   0x58(DI), R9     \
    MOVQ   0x60(DI), R10    \
    MOVQ   0x68(DI), R11    \
    ADCQ   $0, R8           \
    ADCQ   $0, R9           \
    ADCQ   $0, R10          \
    ADCQ   $0, R11          \
    MOVQ   R8, 0x50(DI)     \
    MOVQ   R9, 0x58(DI)     \
    MOVQ   R10, 0x60(DI)    \
    MOVQ   R11, 0x68(DI)    \
    \
    MUL23                   \
    XORQ   CX, CX           \
    ADDQ   0x28(DI), R8     \
    ADCQ   0x30(DI), R9     \
    ADCQ   0x38(DI), R10    \
    ADCQ   0x40(DI), R11    \
    ADCQ   0x48(DI), R12    \
    ADCQ   0x50(DI), R13    \
    ADCQ   0x58(DI), CX     \
    MOVQ   R8, 0x28(DI)     \
    MOVQ   R9, 0x30(DI)     \
    MOVQ   R10, 0x38(DI)    \
    MOVQ   R11, 0x40(DI)    \
    MOVQ   R12, 0x48(DI)    \
    MOVQ   R13, 0x50(DI)    \
    MOVQ   CX, 0x58(DI)     \
    MOVQ   0x60(DI), R8     \
    MOVQ   0x68(DI), R9     \
    ADCQ   $0, R8           \
    ADCQ   $0, R9           \
    MOVQ   R8, 0x60(DI)     \
    MOVQ   R9, 0x68(DI)     \
    \
    MUL45                   \
    XORQ   CX, CX           \
    ADDQ   0x38(DI), R8     \
    ADCQ   0x40(DI), R9     \
    ADCQ   0x48(DI), R10    \
    ADCQ   0x50(DI), R11    \
    ADCQ   0x58(DI), R12    \
    ADCQ   0x60(DI), R13    \
    ADCQ   0x68(DI), CX     \
    MOVQ   R8,   0x0(SI)    \ // OUT0
    MOVQ   R9,   0x8(SI)    \ // OUT1
    MOVQ   R10, 0x48(DI)    \
    MOVQ   R11, 0x50(DI)    \
    MOVQ   R12, 0x58(DI)    \
    MOVQ   R13, 0x60(DI)    \
    MOVQ   CX, 0x68(DI)     \
    \
    MUL67                   \
    ADDQ   0x48(DI), R8     \
    ADCQ   0x50(DI), R9     \
    ADCQ   0x58(DI), R10    \
    ADCQ   0x60(DI), R11    \
    ADCQ   0x68(DI), R12    \
    MOVQ   R8,  0x10(SI)    \ // OUT2
    MOVQ   R9,  0x18(SI)    \ // OUT3
    MOVQ   R10, 0x20(SI)    \ // OUT4
    MOVQ   R11, 0x28(SI)    \ // OUT5
    MOVQ   R12, 0x30(SI)      // OUT6

TEXT ·rdcP434(SB),$0-16
    MOVQ    z+0(FP), SI
    MOVQ    x+8(FP), DI
    CMPB    ·HasADXandBMI2(SB), $1
    JE      redc_bdw
#define MUL01 MUL128x256( 0,DI,·P434p1+(8*P434_P1_ZEROS),R8,R9,R10,R11,R12,R13,R14,CX)
#define MUL23 MUL128x256(16,DI,·P434p1+(8*P434_P1_ZEROS),R8,R9,R10,R11,R12,R13,R14,CX)
#define MUL45 MUL128x256(32,DI,·P434p1+(8*P434_P1_ZEROS),R8,R9,R10,R11,R12,R13,R14,CX)
#define MUL67  MUL64x256(48,DI,·P434p1+(8*P434_P1_ZEROS),R8,R9,R10,R11,R12,R13)
    REDC_MULQ(MUL01, MUL23, MUL45, MUL67)
#undef MUL01
#undef MUL23
#undef MUL45
#undef MUL67
    RET

// 434-bit montgomery reduction Uses MULX/ADOX/ADCX instructions
// available on Broadwell micro-architectures and newer.
redc_bdw:
#define MULX01 MULX128x256(R14,·P434p1+(8*P434_P1_ZEROS),R9 ,R10,R11,R12,R13)
#define MULX23 MULX128x256(R8 ,·P434p1+(8*P434_P1_ZEROS),BP ,R12,R13,R14,CX )
#define MULX45 MULX128x256(BX ,·P434p1+(8*P434_P1_ZEROS),R9 ,R10,BP ,R12,R13)
#define MULX67 MULX64x256 (    ·P434p1+(8*P434_P1_ZEROS),BX ,R8 ,R9 ,R11,CX )
    REDC_MULX(·P434p1+(8*P434_P1_ZEROS)+0(SB), MULX01, MULX23, MULX45, MULX67)
#undef MULX01
#undef MULX23
#undef MULX45
#undef MULX67
    RET
