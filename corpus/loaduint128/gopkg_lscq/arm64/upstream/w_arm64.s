// Isolated wrapper: build tags + #include of the original file only
// (no instruction changes).
//go:build arm64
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

TEXT ·loadUint128(SB),NOSPLIT,$0-24
	MOVD	ptr+0(FP), R0
	LDAXP	(R0), (R0, R1)
	MOVD	R0, ret+8(FP)
	MOVD	R1, ret+16(FP)
	RET
