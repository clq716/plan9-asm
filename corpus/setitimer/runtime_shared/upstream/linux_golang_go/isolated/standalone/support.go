package setittimer

// timeval and itimerval mirror the Linux kernel structs consumed by
// setitimer (struct timeval uses microseconds, 16 bytes each).
type timeval struct {
	sec  int64
	usec int64
}

type itimerval struct {
	interval timeval
	value    timeval
}
