package big

type Word = uint64

//go:noescape
func rshVU(z, x []Word, s uint) (c Word)
