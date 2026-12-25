//go:build linux && (amd64 || arm64)

package runtime

import "syscall"

type epollevent = syscall.EpollEvent
