package target

type timespec struct {
	Sec  int64
	Nsec int64
}

type itimerspec struct {
	Interval timespec
	Value    timespec
}

//go:noescape
func timer_settime(timerid int32, flags int32, new, old *itimerspec) int32
