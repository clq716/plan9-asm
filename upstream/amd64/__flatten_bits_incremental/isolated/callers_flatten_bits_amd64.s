//+build !noasm !appengine gc

#define MASK    AX
#define INDEX   BX
#define ZEROS   CX
#define CARRIED DX
#define SHIFTS  R8
#define POSITION R10

TEXT ·_flatten_bits_incremental(SB), $0-40

	MOVQ base_ptr+0(FP), DI
	MOVQ pbase+8(FP), SI
	MOVQ mask+16(FP), MASK
	MOVQ carried+24(FP), R11
	MOVQ position+32(FP), R12
	MOVQ (SI), INDEX
	MOVQ (R11), CARRIED
	MOVQ (R12), POSITION
	CALL ·__flatten_bits_incremental(SB)
	MOVQ POSITION, (R12)
	MOVQ CARRIED, (R11)
	MOVQ INDEX, (SI)
	RET

