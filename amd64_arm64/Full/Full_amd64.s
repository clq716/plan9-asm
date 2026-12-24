#include "textflag.h"

TEXT ·Full(SB),NOSPLIT,$0
      MFENCE      // x86 TSO allows store-load reordering; MFENCE prevents it
      RET
