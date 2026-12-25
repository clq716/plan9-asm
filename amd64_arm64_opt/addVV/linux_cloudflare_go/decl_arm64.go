package big

type Word uint

//go:noescape
func addVV(z, x, y []Word) (c Word)
