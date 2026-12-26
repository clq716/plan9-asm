package big

type Word uint

//go:noescape
func addVW(z, x []Word, y Word) (c Word)
