package runtime

func epollwait(epfd int32, ev *epollevent, nev, timeout int32) int32
