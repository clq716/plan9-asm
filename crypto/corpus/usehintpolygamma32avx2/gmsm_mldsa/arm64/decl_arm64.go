package mldsa

type fieldElement uint32

// useHintPolyGamma32NEON sets out[i] to UseHint(h[i], r[i]) for gamma2 = (q-1)/32 and 256
// coefficients. h[i] must be 0 or 1 and r[i] in [0, q). Results are below 16. out may
// be h or r. The running time does not depend on the values.
// Other values are not detected; their results can differ from amd64.
//
//go:noescape
func useHintPolyGamma32NEON(h, r, out *fieldElement)
