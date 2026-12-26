package big

type Word uint

//go:noescape
func addMulVVW(z, x []Word, y Word) (c Word)
