package snappy

//go:noescape
func extendMatch(src []byte, i, j int) int
