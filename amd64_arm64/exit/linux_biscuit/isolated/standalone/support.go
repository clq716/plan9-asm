package exit

// hackmode and hack_exit satisfy the biscuit amd64 body branch.
// hackmode stays zero so the real SYS_exit_group path is taken.
var hackmode uintptr

// hack_exit is the unreachable branch target of the biscuit amd64 body.
//
//go:noinline
func hack_exit(code int32) {}
