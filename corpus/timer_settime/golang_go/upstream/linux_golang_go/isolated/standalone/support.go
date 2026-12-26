package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
var hackmode uintptr

// Linux kernel timespec and itimerspec layouts (16 and 32 bytes).
type timespec struct {
	Sec  int64
	Nsec int64
}

type itimerspec struct {
	Interval timespec
	Value    timespec
}
