package setittimer

type timeval struct {
	sec  int64
	usec int64
}

type itimerval struct {
	interval timeval
	value    timeval
}

//go:noescape
func setitimer(mode int32, new, old *itimerval)
