//+build !noasm !appengine gc


#define NLD_CONST Z26

TEXT ·__find_newline_delimiters_avx512(SB), 7, $0
	VPCMPEQB Z8, NLD_CONST, K1
	KMOVQ    K1, BX
	ANDNQ    BX, DX, BX        // clear out newline delimiters enclosed in quotes
	RET
