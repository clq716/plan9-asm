package target

//go:noescape
func open(name *byte, mode, perm int32) int32
