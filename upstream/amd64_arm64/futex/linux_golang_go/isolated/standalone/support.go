package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
var hackmode uintptr

// Linux kernel timespec layout (16 bytes).
type timespec struct {
	Sec  int64
	Nsec int64
}
