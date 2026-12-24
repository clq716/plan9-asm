#include "textflag.h"

// func xorbkd(x []byte)
TEXT ·xorbkd(SB),NOSPLIT,$0
  MOVQ x+0(FP), SI
  MOVQ x_len+8(FP), CX  // x.len
  MOVQ x+0(FP), DI
  ADDQ CX, SI       // x[-8]
  SUBQ $8, SI
  ADDQ CX, DI       // x[-4]
  SUBQ $4, DI
  SUBQ $4, CX
xorbkdloop:
  MOVL (SI), AX
  XORL AX, (DI)
  SUBQ $4, SI
  SUBQ $4, DI
  SUBQ $4, CX

  CMPL CX, $0
  JE xorbkddone
  
  JMP xorbkdloop

xorbkddone:        
  RET
