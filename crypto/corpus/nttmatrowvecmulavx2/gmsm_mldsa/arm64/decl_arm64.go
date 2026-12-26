package mldsa

type fieldElement uint32

type nttElement [256]fieldElement

// nttMatRowVecMulNEON sets dst[i] = sum of vec[j][i]*matRow[j][i]*2^-32 mod q over
// j < len, q = 8380417. vec and matRow point to len polynomials in a row with
// coefficients in [0, q); the results are in [0, q). If len <= 0, dst is unchanged.
// dst may be one of the input polynomials.
// Other coefficients are not detected; their results can differ from amd64.
//
//go:noescape
func nttMatRowVecMulNEON(dst, vec, matRow *nttElement, len int)
