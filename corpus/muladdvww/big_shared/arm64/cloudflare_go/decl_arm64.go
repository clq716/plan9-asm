package big

type Word uint

//go:noescape
func mulAddVWW(z, x []Word, y, r Word) (c Word)
