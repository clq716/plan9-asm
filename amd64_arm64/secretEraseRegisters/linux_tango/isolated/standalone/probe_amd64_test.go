//go:build amd64

package rtsecret

import "testing"

const (
	snapGPStart  = 0
	snapGPCount  = 13
	snapXMMStart = 13
	snapBPBefore = 45
	snapBPAfter  = 46
	snapSPBefore = 47
	snapSPAfter  = 48
	snapGBefore  = 49
	snapGAfter   = 50
	snapWords    = 51
)

var snapGPNames = []string{"AX", "BX", "CX", "DX", "DI", "SI", "R8", "R9", "R10", "R11", "R12", "R13", "R15"}

func testProbeErase(t *testing.T) {
	var out [snapWords]uint64
	probeErase(&out[0])
	for i, name := range snapGPNames {
		if got := out[snapGPStart+i]; got != 0 {
			t.Errorf("%s = %#x after secretEraseRegisters, want 0", name, got)
		}
	}
	for n := 0; n < 16; n++ {
		lo := out[snapXMMStart+2*n]
		hi := out[snapXMMStart+2*n+1]
		if lo != 0 || hi != 0 {
			t.Errorf("XMM%d = %#x%016x after secretEraseRegisters, want 0", n, hi, lo)
		}
	}
	if out[snapBPBefore] == 0 {
		t.Errorf("BP before = 0, expected a live frame pointer")
	}
	if out[snapBPBefore] != out[snapBPAfter] {
		t.Errorf("BP changed across secretEraseRegisters: before=%#x after=%#x", out[snapBPBefore], out[snapBPAfter])
	}
	if out[snapSPBefore] == 0 {
		t.Errorf("SP before = 0")
	}
	if out[snapSPBefore] != out[snapSPAfter] {
		t.Errorf("SP changed across secretEraseRegisters: before=%#x after=%#x", out[snapSPBefore], out[snapSPAfter])
	}
	if out[snapGBefore] == 0 {
		t.Errorf("g(R14) before = 0")
	}
	if out[snapGBefore] != out[snapGAfter] {
		t.Errorf("g(R14) changed across secretEraseRegisters: before=%#x after=%#x", out[snapGBefore], out[snapGAfter])
	}
}
