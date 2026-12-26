package big

type Word uint

//go:noescape
func subVV(z, x, y []Word) (c Word)
