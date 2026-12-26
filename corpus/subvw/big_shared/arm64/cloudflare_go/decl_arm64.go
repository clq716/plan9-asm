package big

type Word uint

//go:noescape
func subVW(z, x []Word, y Word) (c Word)
