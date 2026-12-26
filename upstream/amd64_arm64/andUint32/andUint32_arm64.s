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

TEXT ·andUint32(SB),NOSPLIT,$0-12
  MOVD    addr+0(FP), R0
  MOVW    val+8(FP), R1
  MOVBU   ·arm64HasATOMICS(SB), R4
  CBZ     R4, load_store_loop
  MVN     R1, R2
  LDCLRALW    R2, (R0), R3
  RET
load_store_loop:
  LDAXRW  (R0), R2
  ANDW    R1, R2
  STLXRW  R2, (R0), R3
  CBNZ    R3, load_store_loop
  RET
