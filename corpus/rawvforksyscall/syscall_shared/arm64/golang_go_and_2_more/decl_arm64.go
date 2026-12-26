package syscall

import "syscall"

type Errno = syscall.Errno

func rawVforkSyscall(trap, a1, a2, a3 uintptr) (r1 uintptr, err Errno)
