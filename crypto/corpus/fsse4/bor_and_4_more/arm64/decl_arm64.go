package blake2b

// f is the BLAKE2b compression function with a variable number of rounds, as
// defined by EIP-152. c0 and c1 are the low and high word of the byte counter;
// flag is XORed into v14: all ones for the final block, 0 for all others. The
// message schedule repeats every 10 rounds; rounds may be 0. The new chaining
// value is left in h.
//
// The run time is proportional to rounds, and the loop cannot be preempted. h
// and m must not overlap.
//
//go:noescape
func f(h *[8]uint64, m *[16]uint64, c0, c1 uint64, flag uint64, rounds uint64)
