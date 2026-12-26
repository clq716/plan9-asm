#include "textflag.h"

// Used by the tests.
// func store(p *pair, v pair)
TEXT ·store(SB), NOSPLIT|NOFRAME, $0-24
	MOVD	p+0(FP), R0
	MOVD	v_a+8(FP), R1
	MOVD	v_b+16(FP), R2
	DMB	$0xb // ISH
	STP	(R1, R2), (R0)
	RET
