package target

//go:noescape
func timer_settime(timerid int32, flags int32, new, old *itimerspec) int32
