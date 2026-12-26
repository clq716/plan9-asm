package guard

// scoresNEON sets out[u] to the sum of q[i]*kt[i*np+u] over i = 0 to 31 for each
// u < np. np must be a multiple of 16 and not negative; q has 32, kt 32*np and out np
// elements. out must not overlap the inputs. The sums start from +0 and are formed
// in the order of i without fused operations, so they have the bits of the amd64 version.
//
//go:noescape
func scoresNEON(q, kt *float32, np int, out *float32)
