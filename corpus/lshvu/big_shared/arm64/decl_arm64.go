package big

type Word = uint

//go:noescape
func lshVU(z, x []Word, s uint) (c Word)
