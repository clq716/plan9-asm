package bitimer

type timespec struct {
	sec  int64
	nsec int64
}

type itimerval struct {
	interval timespec
	value    timespec
}

var hackmode uintptr

//go:noescape
func setitimer(mode int32, new, old *itimerval)
