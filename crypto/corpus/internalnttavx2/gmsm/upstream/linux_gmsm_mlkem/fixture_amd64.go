// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2024 The Go Authors. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field.go, field_amd64.go, field_mont.go, mlkem768.go.

//go:build amd64 && !purego

package mlkem

type fieldElement uint16

type ringElement [n]fieldElement

var gammaMulTable [256]fieldElement

var nttTwiddleL8Precomp [128]fieldElement

var nttTwiddleL4Precomp [128]fieldElement

var nttTwiddleL2Precomp [128]fieldElement

var inttTwiddleL8Precomp [128]fieldElement

var inttTwiddleL4Precomp [128]fieldElement

var inttTwiddleL2Precomp [128]fieldElement

func init() {
	const montOne fieldElement = 2285

	for i, g := range gammasMontgomery {
		gammaMulTable[2*i] = montOne
		gammaMulTable[2*i+1] = g
	}

	for block := 0; block < 8; block++ {
		base8 := block * 16
		z8 := 16 + block*2
		for i := 0; i < 8; i++ {
			nttTwiddleL8Precomp[base8+i] = zetasMontgomery[z8]
			nttTwiddleL8Precomp[base8+8+i] = zetasMontgomery[z8+1]
		}

		base4 := block * 16
		z4 := 32 + block*4
		for i := 0; i < 4; i++ {
			nttTwiddleL4Precomp[base4+i] = zetasMontgomery[z4]
			nttTwiddleL4Precomp[base4+4+i] = zetasMontgomery[z4+1]
			nttTwiddleL4Precomp[base4+8+i] = zetasMontgomery[z4+2]
			nttTwiddleL4Precomp[base4+12+i] = zetasMontgomery[z4+3]
		}

		base2 := block * 16
		z2 := 64 + block*8
		z0 := zetasMontgomery[z2+0]
		z1 := zetasMontgomery[z2+1]
		z2v := zetasMontgomery[z2+2]
		z3 := zetasMontgomery[z2+3]
		z4v := zetasMontgomery[z2+4]
		z5 := zetasMontgomery[z2+5]
		z6 := zetasMontgomery[z2+6]
		z7 := zetasMontgomery[z2+7]
		nttTwiddleL2Precomp[base2+0] = z0
		nttTwiddleL2Precomp[base2+1] = z0
		nttTwiddleL2Precomp[base2+2] = z1
		nttTwiddleL2Precomp[base2+3] = z1
		nttTwiddleL2Precomp[base2+4] = z4v
		nttTwiddleL2Precomp[base2+5] = z4v
		nttTwiddleL2Precomp[base2+6] = z5
		nttTwiddleL2Precomp[base2+7] = z5
		nttTwiddleL2Precomp[base2+8] = z2v
		nttTwiddleL2Precomp[base2+9] = z2v
		nttTwiddleL2Precomp[base2+10] = z3
		nttTwiddleL2Precomp[base2+11] = z3
		nttTwiddleL2Precomp[base2+12] = z6
		nttTwiddleL2Precomp[base2+13] = z6
		nttTwiddleL2Precomp[base2+14] = z7
		nttTwiddleL2Precomp[base2+15] = z7

		iz8 := 31 - block*2
		for i := 0; i < 8; i++ {
			inttTwiddleL8Precomp[base8+i] = zetasMontgomery[iz8]
			inttTwiddleL8Precomp[base8+8+i] = zetasMontgomery[iz8-1]
		}

		iz4 := 63 - block*4
		for i := 0; i < 4; i++ {
			inttTwiddleL4Precomp[base4+i] = zetasMontgomery[iz4]
			inttTwiddleL4Precomp[base4+4+i] = zetasMontgomery[iz4-1]
			inttTwiddleL4Precomp[base4+8+i] = zetasMontgomery[iz4-2]
			inttTwiddleL4Precomp[base4+12+i] = zetasMontgomery[iz4-3]
		}

		iz2 := 127 - block*8
		iz0 := zetasMontgomery[iz2]
		iz1 := zetasMontgomery[iz2-1]
		iz2v := zetasMontgomery[iz2-2]
		iz3 := zetasMontgomery[iz2-3]
		iz4v := zetasMontgomery[iz2-4]
		iz5 := zetasMontgomery[iz2-5]
		iz6 := zetasMontgomery[iz2-6]
		iz7 := zetasMontgomery[iz2-7]
		inttTwiddleL2Precomp[base2+0] = iz0
		inttTwiddleL2Precomp[base2+1] = iz0
		inttTwiddleL2Precomp[base2+2] = iz1
		inttTwiddleL2Precomp[base2+3] = iz1
		inttTwiddleL2Precomp[base2+4] = iz4v
		inttTwiddleL2Precomp[base2+5] = iz4v
		inttTwiddleL2Precomp[base2+6] = iz5
		inttTwiddleL2Precomp[base2+7] = iz5
		inttTwiddleL2Precomp[base2+8] = iz2v
		inttTwiddleL2Precomp[base2+9] = iz2v
		inttTwiddleL2Precomp[base2+10] = iz3
		inttTwiddleL2Precomp[base2+11] = iz3
		inttTwiddleL2Precomp[base2+12] = iz6
		inttTwiddleL2Precomp[base2+13] = iz6
		inttTwiddleL2Precomp[base2+14] = iz7
		inttTwiddleL2Precomp[base2+15] = iz7
	}
}

const n = 256

var gammasMontgomery = [128]fieldElement{
	2226, 1103, 430, 2899, 555, 2774, 843, 2486,
	2078, 1251, 871, 2458, 1550, 1779, 105, 3224,
	422, 2907, 587, 2742, 177, 3152, 3094, 235,
	3038, 291, 2869, 460, 1574, 1755, 1653, 1676,
	3083, 246, 778, 2551, 1159, 2170, 3182, 147,
	2552, 777, 1483, 1846, 2727, 602, 1119, 2210,
	1739, 1590, 644, 2685, 2457, 872, 349, 2980,
	418, 2911, 329, 3000, 3173, 156, 3254, 75,
	817, 2512, 1097, 2232, 603, 2726, 610, 2719,
	1322, 2007, 2044, 1285, 1864, 1465, 384, 2945,
	2114, 1215, 3193, 136, 1218, 2111, 1994, 1335,
	2455, 874, 220, 3109, 2142, 1187, 1670, 1659,
	2144, 1185, 1799, 1530, 2051, 1278, 794, 2535,
	1819, 1510, 2475, 854, 2459, 870, 478, 2851,
	3221, 108, 3021, 308, 996, 2333, 991, 2338,
	958, 2371, 1869, 1460, 1522, 1807, 1628, 1701,
}

var zetasMontgomery = [128]fieldElement{
	2285, 2571, 2970, 1812, 1493, 1422, 287, 202,
	3158, 622, 1577, 182, 962, 2127, 1855, 1468,
	573, 2004, 264, 383, 2500, 1458, 1727, 3199,
	2648, 1017, 732, 608, 1787, 411, 3124, 1758,
	1223, 652, 2777, 1015, 2036, 1491, 3047, 1785,
	516, 3321, 3009, 2663, 1711, 2167, 126, 1469,
	2476, 3239, 3058, 830, 107, 1908, 3082, 2378,
	2931, 961, 1821, 2604, 448, 2264, 677, 2054,
	2226, 430, 555, 843, 2078, 871, 1550, 105,
	422, 587, 177, 3094, 3038, 2869, 1574, 1653,
	3083, 778, 1159, 3182, 2552, 1483, 2727, 1119,
	1739, 644, 2457, 349, 418, 329, 3173, 3254,
	817, 1097, 603, 610, 1322, 2044, 1864, 384,
	2114, 3193, 1218, 1994, 2455, 220, 2142, 1670,
	2144, 1799, 2051, 794, 1819, 2475, 2459, 478,
	3221, 3021, 996, 991, 958, 1869, 1522, 1628,
}
