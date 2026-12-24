// +build amd64,!purego

#include "textflag.h"
#include "include/bd7d7a5ec1127ea2_fp_amd64.h"

// fpModp sets e to zero if it is equal to p. This is the only case where c
// will not naturally be reduced to canonical form.
// func fpMod(c *fp)
TEXT ·fpMod(SB),0,$0-8
    MOVQ c+0(FP), DI
    _fpMod(0(DI))
    RET
