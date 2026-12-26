package goroutineid

import (
	"bytes"
	"runtime"
	"strconv"
)

func stackID() uint64 {
	var buf [64]byte
	header := buf[:runtime.Stack(buf[:], false)]
	header, _ = bytes.CutPrefix(header, []byte("goroutine "))
	digits, _, _ := bytes.Cut(header, []byte(" "))
	id, err := strconv.ParseUint(string(digits), 10, 64)
	if err != nil {
		panic("goroutineid: unrecognized goroutine header " + strconv.Quote(string(header)))
	}
	return id
}
