package big

import _ "unsafe"

type Word uint

//go:linkname subVV
//go:noescape
func subVV(z, x, y []Word) (c Word)
