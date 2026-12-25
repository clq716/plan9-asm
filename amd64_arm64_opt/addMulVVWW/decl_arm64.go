package big

type Word = uint64

//go:noescape
func addMulVVWW(z, x, y []Word, m, a Word) (c Word)
