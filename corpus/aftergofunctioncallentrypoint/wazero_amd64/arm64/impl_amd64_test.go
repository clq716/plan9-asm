//go:build plan9_record

package amd64

import (
	"encoding/binary"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: afterGoFunctionCallEntrypoint},
}

// portStub returns machine code that stores the context register, SP and FP at rec
// and returns to Go the way wazevo's code does.
func portStub(rec uint64) []byte {
	return append(append(binary.LittleEndian.AppendUint64([]byte{0x49, 0xba}, rec), // mov r10, rec
		0x49, 0x89, 0x02, // mov [r10], rax
		0x49, 0x89, 0x62, 0x08, // mov [r10+8], rsp
		0x49, 0x89, 0x6a, 0x10), // mov [r10+16], rbp
		portReturn...)
}

var portReturn = []byte{
	0x48, 0x8b, 0x68, 0x10, // mov rbp, [rax+16]
	0x48, 0x8b, 0x60, 0x18, // mov rsp, [rax+24]
	0xc3, // ret
}

// portSaved returns the return address that was saved, and what is wrong with the
// frame pointer the machine code got.
func portSaved(ctx []uint64, fp uint64) (ret uint64, fault string) {
	if portRec.fp != fp {
		fault = "frame pointer is not the argument"
	}
	return *(*uint64)(portPtr(ctx[3])), fault
}
