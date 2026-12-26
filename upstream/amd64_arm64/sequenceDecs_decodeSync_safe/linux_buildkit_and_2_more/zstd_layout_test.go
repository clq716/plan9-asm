//go:build (amd64 || arm64) && !appengine && !noasm && gc

package zstd

import (
	"unsafe"
)

func checkZstdLayout(t testingTB) {
	t.Helper()
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"bitReader.in", unsafe.Offsetof(bitReader{}.in), 0},
		{"bitReader.value", unsafe.Offsetof(bitReader{}.value), 24},
		{"bitReader.cursor", unsafe.Offsetof(bitReader{}.cursor), 32},
		{"bitReader.bitsRead", unsafe.Offsetof(bitReader{}.bitsRead), 40},
		{"fseDecoder.actualTableLog", unsafe.Offsetof(fseDecoder{}.actualTableLog), 4098},
		{"fseDecoder.maxBits", unsafe.Offsetof(fseDecoder{}.maxBits), 4099},
		{"fseState.dt", unsafe.Offsetof(fseState{}.dt), 0},
		{"fseState.state", unsafe.Offsetof(fseState{}.state), 24},
		{"sequenceDec.fse", unsafe.Offsetof(sequenceDec{}.fse), 0},
		{"sequenceDec.state", unsafe.Offsetof(sequenceDec{}.state), 8},
		{"sequenceDec.repeat", unsafe.Offsetof(sequenceDec{}.repeat), 40},
		{"sequenceDecs.prevOffset", unsafe.Offsetof(sequenceDecs{}.prevOffset), 144},
		{"sequenceDecs.literals", unsafe.Offsetof(sequenceDecs{}.literals), 192},
		{"sequenceDecs.out", unsafe.Offsetof(sequenceDecs{}.out), 216},
		{"sequenceDecs.nSeqs", unsafe.Offsetof(sequenceDecs{}.nSeqs), 240},
		{"sequenceDecs.br", unsafe.Offsetof(sequenceDecs{}.br), 248},
		{"sequenceDecs.seqSize", unsafe.Offsetof(sequenceDecs{}.seqSize), 256},
		{"sequenceDecs.windowSize", unsafe.Offsetof(sequenceDecs{}.windowSize), 264},
		{"sequenceDecs.maxBits", unsafe.Offsetof(sequenceDecs{}.maxBits), 272},
		{"sequenceDecs.maxSyncLen", unsafe.Offsetof(sequenceDecs{}.maxSyncLen), 280},
		{"decodeSyncAsmContext.llTable", unsafe.Offsetof(decodeSyncAsmContext{}.llTable), 0},
		{"decodeSyncAsmContext.mlTable", unsafe.Offsetof(decodeSyncAsmContext{}.mlTable), 24},
		{"decodeSyncAsmContext.ofTable", unsafe.Offsetof(decodeSyncAsmContext{}.ofTable), 48},
		{"decodeSyncAsmContext.llState", unsafe.Offsetof(decodeSyncAsmContext{}.llState), 72},
		{"decodeSyncAsmContext.mlState", unsafe.Offsetof(decodeSyncAsmContext{}.mlState), 80},
		{"decodeSyncAsmContext.ofState", unsafe.Offsetof(decodeSyncAsmContext{}.ofState), 88},
		{"decodeSyncAsmContext.iteration", unsafe.Offsetof(decodeSyncAsmContext{}.iteration), 96},
		{"decodeSyncAsmContext.litRemain", unsafe.Offsetof(decodeSyncAsmContext{}.litRemain), 104},
		{"decodeSyncAsmContext.out", unsafe.Offsetof(decodeSyncAsmContext{}.out), 112},
		{"decodeSyncAsmContext.outPosition", unsafe.Offsetof(decodeSyncAsmContext{}.outPosition), 136},
		{"decodeSyncAsmContext.literals", unsafe.Offsetof(decodeSyncAsmContext{}.literals), 144},
		{"decodeSyncAsmContext.litPosition", unsafe.Offsetof(decodeSyncAsmContext{}.litPosition), 168},
		{"decodeSyncAsmContext.history", unsafe.Offsetof(decodeSyncAsmContext{}.history), 176},
		{"decodeSyncAsmContext.windowSize", unsafe.Offsetof(decodeSyncAsmContext{}.windowSize), 200},
		{"decodeSyncAsmContext.ll", unsafe.Offsetof(decodeSyncAsmContext{}.ll), 208},
		{"decodeSyncAsmContext.ml", unsafe.Offsetof(decodeSyncAsmContext{}.ml), 216},
		{"decodeSyncAsmContext.mo", unsafe.Offsetof(decodeSyncAsmContext{}.mo), 224},
		{"decodeAsmContext.llTable", unsafe.Offsetof(decodeAsmContext{}.llTable), 0},
		{"decodeAsmContext.llState", unsafe.Offsetof(decodeAsmContext{}.llState), 72},
		{"decodeAsmContext.iteration", unsafe.Offsetof(decodeAsmContext{}.iteration), 96},
		{"decodeAsmContext.seqs", unsafe.Offsetof(decodeAsmContext{}.seqs), 104},
		{"decodeAsmContext.litRemain", unsafe.Offsetof(decodeAsmContext{}.litRemain), 128},
		{"executeAsmContext.seqs", unsafe.Offsetof(executeAsmContext{}.seqs), 0},
		{"executeAsmContext.seqIndex", unsafe.Offsetof(executeAsmContext{}.seqIndex), 24},
		{"executeAsmContext.out", unsafe.Offsetof(executeAsmContext{}.out), 32},
		{"executeAsmContext.history", unsafe.Offsetof(executeAsmContext{}.history), 56},
		{"executeAsmContext.literals", unsafe.Offsetof(executeAsmContext{}.literals), 80},
		{"executeAsmContext.outPosition", unsafe.Offsetof(executeAsmContext{}.outPosition), 104},
		{"executeAsmContext.litPosition", unsafe.Offsetof(executeAsmContext{}.litPosition), 112},
		{"executeAsmContext.windowSize", unsafe.Offsetof(executeAsmContext{}.windowSize), 120},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Fatalf("offsetof %s = %d, want %d", c.name, c.got, c.want)
		}
	}
	if unsafe.Sizeof(sequenceDec{}) != 48 {
		t.Fatalf("sizeof sequenceDec = %d, want 48", unsafe.Sizeof(sequenceDec{}))
	}
	if unsafe.Sizeof(fseDecoder{}) != 5128 {
		t.Fatalf("sizeof fseDecoder = %d, want 5128", unsafe.Sizeof(fseDecoder{}))
	}
	if unsafe.Sizeof(decodeSyncAsmContext{}) != ctxSyncSize {
		t.Fatalf("sizeof decodeSyncAsmContext = %d, want %d", unsafe.Sizeof(decodeSyncAsmContext{}), ctxSyncSize)
	}
	if unsafe.Sizeof(decodeAsmContext{}) != 136 {
		t.Fatalf("sizeof decodeAsmContext = %d, want 136", unsafe.Sizeof(decodeAsmContext{}))
	}
	if unsafe.Sizeof(executeAsmContext{}) != 128 {
		t.Fatalf("sizeof executeAsmContext = %d, want 128", unsafe.Sizeof(executeAsmContext{}))
	}
	if unsafe.Sizeof(sequenceDecs{}) != seqDecsSize {
		t.Fatalf("sizeof sequenceDecs = %d, want %d", unsafe.Sizeof(sequenceDecs{}), seqDecsSize)
	}
}

