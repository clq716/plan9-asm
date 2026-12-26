package runtime

type epollevent struct {
	events uint32
	pad    [4]byte
	data   uint64
}

func epollwait(epfd int32, ev *epollevent, nev, timeout int32) int32
