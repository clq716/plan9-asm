//+build !noasm !appengine gc


TEXT ·__find_newline_delimiters(SB), 7, $0
	MOVQ         $0x0a, BX // get newline
	MOVQ         BX, X11
	VPBROADCASTB X11, Y11

	VPCMPEQB  Y8, Y11, Y10
	VPCMPEQB  Y9, Y11, Y11
	VPMOVMSKB Y10, BX
	VPMOVMSKB Y11, CX
	SHLQ      $32, CX
	ORQ       CX, BX       // BX is resulting mask of newline chars
	ANDNQ     BX, DX, BX   // clear out newline delimiters enclosed in quotes
	RET
