package biwrite

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
// It stays zero, so the real SYS_write path runs.
var hackmode uintptr
