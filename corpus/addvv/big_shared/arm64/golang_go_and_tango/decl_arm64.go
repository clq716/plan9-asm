package big

import _ "unsafe"

type Word uint

//go:linkname addVV
//go:noescape
func addVV(z, x, y []Word) (c Word)
