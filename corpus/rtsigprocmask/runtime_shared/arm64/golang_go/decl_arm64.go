package target

type sigset uint64

//go:noescape
func rtsigprocmask(how int32, new, old *sigset, size int32)
