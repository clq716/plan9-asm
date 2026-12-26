package decoder

import "unsafe"

//go:noescape
func scanBlockAVX2(p unsafe.Pointer, m *scanMasks)
