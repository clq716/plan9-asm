#include "textflag.h"


TEXT ·LoadUint16(SB),NOSPLIT,$0-10
      MOVQ    ptr+0(FP), AX
      MOVWLZX (AX), CX
      MOVW    CX, ret+8(FP)
      RET
