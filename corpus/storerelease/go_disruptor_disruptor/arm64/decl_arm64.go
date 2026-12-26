package disruptor

import "sync/atomic"

// storeRelease stores value in *address with a single 64-bit release store:
// whoever loads value with an acquire load also sees every load and store made
// before the call. It is not a full fence; later accesses may become visible
// before it. The race detector does not see it.
//
//go:noescape
func storeRelease(address *atomic.Int64, value int64)
