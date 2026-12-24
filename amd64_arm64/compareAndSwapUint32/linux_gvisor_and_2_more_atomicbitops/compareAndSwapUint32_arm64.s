// Copyright 2019 The gVisor Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// +build arm64

#include "textflag.h"

TEXT ·compareAndSwapUint32(SB),NOSPLIT,$0-20
  MOVD    addr+0(FP), R0
  MOVW    old+8(FP), R1
  MOVW    new+12(FP), R2
  MOVBU   ·arm64HasATOMICS(SB), R4
  CBZ     R4, load_store_loop
  CASALW  R1, (R0), R2
  MOVW    R1, ret+16(FP)
  RET
load_store_loop:
  LDAXRW  (R0), R3
  CMPW    R1, R3
  BNE     ok
  STLXRW  R2, (R0), R4
  CBNZ    R4, load_store_loop
ok:
  MOVW    R3, ret+16(FP)
  RET
