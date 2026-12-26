package syscall

import "syscall"

type Errno = syscall.Errno

func rawVforkSyscall(trap, a1 uintptr) (r1 uintptr, err Errno)
