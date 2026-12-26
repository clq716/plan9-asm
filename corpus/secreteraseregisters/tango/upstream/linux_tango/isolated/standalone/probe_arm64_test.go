//go:build arm64

package rtsecret

import "testing"

const (
	snapGPStart  = 0
	snapGPCount  = 27
	snapVStart   = 27
	snapGBefore  = 91
	snapGAfter   = 92
	snapBPBefore = 93
	snapBPAfter  = 94
	snapSPBefore = 95
	snapSPAfter  = 96
	snapWords    = 97
)

var snapGPNames = []string{
	"R0", "R1", "R2", "R3", "R4", "R5", "R6", "R7", "R8",
	"R9", "R10", "R11", "R12", "R13", "R14", "R15", "R16", "R17",
	"R19", "R20", "R21", "R22", "R23", "R24", "R25", "R26", "R27",
}

func testProbeErase(t *testing.T) {
	var out [snapWords]uint64
	probeErase(&out[0])
	for i, name := range snapGPNames {
		if got := out[snapGPStart+i]; got != 0 {
			t.Errorf("%s = %#x after secretEraseRegisters, want 0", name, got)
		}
	}
	for n := 0; n < 32; n++ {
		lo := out[snapVStart+2*n]
		hi := out[snapVStart+2*n+1]
		if lo != 0 || hi != 0 {
			t.Errorf("V%d = %#x%016x after secretEraseRegisters, want 0", n, hi, lo)
		}
	}
	if out[snapGBefore] == 0 {
		t.Errorf("g(R28) before = 0")
	}
	if out[snapGBefore] != out[snapGAfter] {
		t.Errorf("g(R28) changed across secretEraseRegisters: before=%#x after=%#x", out[snapGBefore], out[snapGAfter])
	}
	if out[snapBPBefore] == 0 {
		t.Errorf("BP(R29) before = 0")
	}
	if out[snapBPBefore] != out[snapBPAfter] {
		t.Errorf("BP(R29) changed across secretEraseRegisters: before=%#x after=%#x", out[snapBPBefore], out[snapBPAfter])
	}
	if out[snapSPBefore] == 0 {
		t.Errorf("SP(R31) before = 0")
	}
	if out[snapSPBefore] != out[snapSPAfter] {
		t.Errorf("SP(R31) changed across secretEraseRegisters: before=%#x after=%#x", out[snapSPBefore], out[snapSPAfter])
	}
}
