//+build !noasm !appengine gc


#define NLD_CONST Z26

TEXT ·__init_newline_delimiters_avx512(SB), 7, $0
	MOVQ         $0x0a, BX     // get newline
	VPBROADCASTB BX, NLD_CONST
	RET
