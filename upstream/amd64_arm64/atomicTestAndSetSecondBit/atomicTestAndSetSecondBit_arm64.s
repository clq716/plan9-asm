// Copyright 2024 ByteDance Inc.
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

#include "textflag.h"
#include "funcdata.h"


TEXT ·atomicTestAndSetSecondBit(SB),NOSPLIT,$0
	MOVD	addr+0(FP), R0
load_store_loop:
	LDAXR	(R0), R1
	ORR 	$(1<<62), R1, R1
	STLXR	R1, (R0), R2
	CBNZ	R2, load_store_loop
	MOVD	R1, val+8(FP)
	RET
