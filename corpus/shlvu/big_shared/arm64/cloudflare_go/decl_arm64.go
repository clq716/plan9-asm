package big

type Word uint

//go:noescape
func shlVU(z, x []Word, s uint) (c Word)
