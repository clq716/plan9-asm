// Copyright 2018 The gVisor Authors.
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

package safecopy

// memclr sets the n bytes following ptr to zeroes. If a SIGSEGV or SIGBUS
// signal is received during the write, it returns the address that caused the
// fault and the number of the signal that was received. Otherwise, it returns
// an unspecified address and a signal number of 0.
//
// Faults are reported as if data were written in order, such that if a fault
// happens at address p, it is safe to assume that all data before
// p-maxRegisterSize has already been successfully written.
//
// If fast is true, memclr may use instructions that write a block of memory at
// once (REP STOSB on amd64, DC ZVA on arm64). If one of them faults, memclr
// continues from where it stopped with fast set to false.
//
//go:noescape
func memclr(ptr uintptr, n uintptr, fast bool) (fault uintptr, sig int32)
