package runtime

// And64 atomically performs *ptr &= v. It is a full barrier like the LOCK prefix on
// amd64: loads and stores before the call are observed before those after it. ptr
// must be 8-byte aligned. The CPU must have the LSE atomics of ARMv8.1.
//
//go:noescape
func And64(ptr *uint64, v uint64)
