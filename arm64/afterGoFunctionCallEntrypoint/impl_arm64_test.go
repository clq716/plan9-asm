package amd64

import (
	"encoding/binary"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: afterGoFunctionCallEntrypoint},
}

func portWords(words ...uint32) (code []byte) {
	for _, w := range words {
		code = binary.LittleEndian.AppendUint32(code, w)
	}
	return code
}

// portStub returns machine code that stores the context register, SP, FP and LR at
// rec, destroys FP and LR, and returns to Go the way wazevo's code does.
func portStub(rec uint64) []byte {
	return binary.LittleEndian.AppendUint64(append(portWords(
		0x58000189, // ldr x9, rec
		0x910003ea, // mov x10, sp
		0xa9002920, // stp x0, x10, [x9]
		0xa901793d, // stp x29, x30, [x9, #16]
		0xaa1f03fd, // mov x29, xzr
		0xaa1f03fe, // mov x30, xzr
	), append(portReturn, portWords(0xd503201f)...)...), rec) // nop
}

var portReturn = portWords(
	0xf940081d, // ldr x29, [x0, #16]
	0xf9400c0a, // ldr x10, [x0, #24]
	0x9100015f, // mov sp, x10
	0xf940101e, // ldr x30, [x0, #32]
	0xd65f03c0, // ret
)

// portSaved returns the return address that was saved, and what is wrong with the
// registers the machine code got.
func portSaved(ctx []uint64, fp uint64) (ret uint64, fault string) {
	if portRec.fp != ctx[2] || portRec.lr != ctx[4] {
		fault = "FP or LR was not saved"
	}
	return ctx[4], fault
}
