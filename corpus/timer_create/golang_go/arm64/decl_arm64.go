package runtime

type sigevent struct{ _ [64]byte }

//go:noescape
func timer_create(clockid int32, sevp *sigevent, timerid *int32) int32
