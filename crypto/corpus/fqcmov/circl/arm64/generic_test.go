//go:build arm64 || plan9_record

package fourq

import (
	"encoding/binary"
	"unsafe"
)

func portWords(p *Fq) []uint64 { return (*[4]uint64)(unsafe.Pointer(p))[:] }

// portGo is a constant-time copy of four words; circl uses subtle.ConstantTimeCopy.
func portGo(x, y *Fq, choice int) {
	m := -uint64(choice)
	x0 := binary.LittleEndian.Uint64(x[0:])
	y0 := binary.LittleEndian.Uint64(y[0:])
	x1 := binary.LittleEndian.Uint64(x[8:])
	y1 := binary.LittleEndian.Uint64(y[8:])
	x2 := binary.LittleEndian.Uint64(x[16:])
	y2 := binary.LittleEndian.Uint64(y[16:])
	x3 := binary.LittleEndian.Uint64(x[24:])
	y3 := binary.LittleEndian.Uint64(y[24:])
	binary.LittleEndian.PutUint64(x[0:], x0^m&(x0^y0))
	binary.LittleEndian.PutUint64(x[8:], x1^m&(x1^y1))
	binary.LittleEndian.PutUint64(x[16:], x2^m&(x2^y2))
	binary.LittleEndian.PutUint64(x[24:], x3^m&(x3^y3))
}
