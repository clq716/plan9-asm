// Greedy LZ77 matcher with a one-entry hash table, written for this port.
// It makes exactly the decisions of the amd64 original.

#include "textflag.h"

#define WINDOW 32767 // mask of distance-1
#define HASHBITS 15
#define HIST 65536 // offset of the histogram, right after the hash table

#define TAB R0   // hash table of uint16 positions
#define SRC R1   // SRC+position is the input byte
#define SRC7 R2  // SRC+7
#define SRC8 R3  // SRC+8
#define PAIR R4  // 31<<10, turns the second byte into a literal
#define END R5   // last position that may start a step
#define FAST R6  // up to this position the tokens cannot run out
#define TOK R7   // next token
#define HL R8    // histogram of literals and lengths, distances are 124 bytes before
#define POS R9   // position
#define P1 R10   // POS+1
#define PP R11   // POS-1
#define DATA R12 // the 8 bytes at POS
#define NEXT R13 // the 8 bytes at POS+1
#define H1 R14   // address of the table entry for the 4 bytes at POS
#define H2 R15   // the same for POS+1
#define N1 R16   // the same for POS+2
#define N2 R17   // the same for POS+3
#define T1 R19
#define T2 R20
#define T3 R21
#define C1 R22 // position of the candidate for POS
#define C2 R23 // position of the candidate for POS+1
#define X1 R24 // the 8 bytes of the candidate, later the difference
#define X2 R25
#define T4 R26
#define HIGH R26 // the 8 bytes at POS+8

// names used after the search
#define LEN R23
#define DIST R17 // distance-1
#define PREV R16

#define HASH(from, to) \
	CRC32CW from, ZR, to          \
	UBFIZ   $1, to, $HASHBITS, to \
	ADD     to, TAB, to

#define COUNT(offset, symbol) \
	ADD   symbol<<2, HL, T1 \
	MOVWU offset(T1), T2    \
	ADD   $1, T2, T2        \
	MOVW  T2, offset(T1)

// LITERAL appends the byte at POS as a token.
#define LITERAL \
	MOVBU  (SRC)(POS), T3  \
	ORR    $0x7800, T3, T4 \
	MOVW.P T4, 4(TOK)      \
	COUNT(0, T3)

// CODE sets T3 to the distance symbol and DIST to the token bits above the
// length: symbol, then the extra bits. Distances up to 4 have no extra bits.
#define CODE \
	ORR  $2, DIST, T1      \
	CLZW T1, T1            \
	MOVD $30, T2           \
	SUB  T1, T2, T1        \ // number of extra bits
	LSR  T1, DIST, T2      \
	LSL  T1, T2, T4        \
	ADD  T1<<1, T2, T3     \
	SUB  T4, DIST, DIST    \
	ADD  DIST<<9, T3, DIST \
	LSL  $10, DIST, DIST

// MATCH appends and counts the token for LEN and DIST.
#define MATCH \
	CODE                 \
	ADD    $254, LEN, T4 \
	ADD    T4, DIST, T1  \
	MOVW.P T1, 4(TOK)    \
	COUNT(0, T4)         \
	COUNT(-124, T3)

// SEARCH prepares the registers for STEP at POS.
#define SEARCH \
	MOVD (SRC)(POS), DATA \
	SUB  $1, POS, PP      \
	LSR  $8, DATA, T2     \
	HASH(DATA, H1)        \
	HASH(T2, H2)

// STEP looks up POS and POS+1 and leaves with two literals in one token if
// neither candidate matches in 4 bytes. The second lookup sees the first update.
#define STEP(PP, P1, H1, H2, N1, N2, first, second) \
	MOVHU  (H1), C1              \
	MOVH   POS, (H1)             \
	ADD    $1, POS, P1           \
	MOVHU  (H2), C2              \
	MOVH   P1, (H2)              \
	SUB    C1, PP, C1            \
	SUB    C2, POS, C2           \
	AND    $WINDOW, C1, C1       \
	AND    $WINDOW, C2, C2       \
	SUB    C1, PP, C1            \
	SUB    C2, POS, C2           \
	MOVD   (SRC)(C1), X1         \
	MOVD   (SRC)(C2), X2         \
	LSR    $16, DATA, N1         \
	LSR    $24, DATA, N2         \
	MOVD   (SRC8)(C1), T1        \
	MOVD   (SRC7)(C2), T2        \
	MOVD   (SRC8)(POS), HIGH     \
	EXTR   $8, DATA, HIGH, NEXT  \
	HASH(N1, N1)                 \
	HASH(N2, N2)                 \
	CMPW   X1, DATA              \
	BEQ    first                 \
	CMPW   X2, NEXT              \
	BEQ    second                \
	ADD    DATA.UXTB<<2, HL, T1  \
	UBFIZ  $10, NEXT, $8, T3     \
	MOVWU  (T1), T2              \
	BFXIL  $0, DATA, $8, T3      \
	ADD    $1, T2, T2            \
	MOVW   T2, (T1)              \
	ADD    NEXT.UXTB<<2, HL, T1  \
	ADD    $2, POS, POS          \
	MOVWU  (T1), T2              \
	ADD    PAIR, T3, T3          \
	EXTR   $16, DATA, HIGH, DATA \
	ADD    $1, T2, T2            \
	MOVW   T2, (T1)              \
	MOVW.P T3, 4(TOK)            \
	CMP    FAST, POS

// func lz77Asm32kL15V3(base *level2context, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token)
TEXT ·lz77Asm32kL15V3(SB), NOSPLIT, $24-112
	MOVD base+0(FP), TAB
	MOVD input_base+8(FP), SRC
	MOVD input_len+16(FP), END
	MOVD processed+32(FP), POS
	MOVD offset+40(FP), T1
	MOVD tokens_base+48(FP), T2
	MOVD tokens_len+56(FP), TOK
	ADD  $HIST, TAB, HL
	ADD  $124, HL, HL
	SUB  T1, POS, T1              // position of input[0]
	SUB  T1, SRC, SRC
	MOVD $0x7C00, PAIR
	ADD  T1, END, END
	SUB  $16, END, END
	ADD  TOK<<2, T2, TOK
	CMP  END, POS
	BGT  done
	CBNZ POS, refill

	// The first byte of a stream is always a literal, because a zero in the
	// table stands for position 0.
	LITERAL
	ADD $1, POS, POS
	CBNZ END, refill

	// Exactly 16 bytes: a step at 1 would load behind the input.
	LDP  (SRC), (T1, T2)
	STP  (T1, T2), buf-24(SP)
	MOVD $buf-24(SP), SRC

refill:
	ADD $7, SRC, SRC7
	ADD $8, SRC, SRC8

	// A step makes at most 2 bytes of tokens per byte of input.
	MOVD tokens_base+48(FP), T1
	MOVD maxToken+72(FP), T2
	ADD  T2<<2, T1, T1            // stop when TOK is greater
	SUBS TOK, T1, T1
	BMI  done
	ADD  T1>>1, POS, FAST
	CMP  END, FAST
	CSEL GT, END, FAST, FAST

	SEARCH

	PCALIGN $64
loop:
	STEP(PP, P1, H1, H2, N1, N2, first, second)
	BGT  more
	STEP(P1, PP, N1, N2, H1, H2, firstOdd, secondOdd)
	BLE  loop

more:
	CMP  END, POS
	BLE  refill

done:
	MOVD tokens_base+48(FP), T1
	MOVD tokens_cap+64(FP), T2
	MOVD processed+32(FP), T3
	MOVD offset+40(FP), T4
	SUB  T1, TOK, TOK
	ASR  $2, TOK, TOK
	SUB  T3, POS, POS
	ADD  T4, POS, POS
	MOVD POS, nOffset+80(FP)
	MOVD T1, ntokens_base+88(FP)
	MOVD TOK, ntokens_len+96(FP)
	MOVD T2, ntokens_cap+104(FP)
	RET

firstOdd:
	MOVD H1, N1
	MOVD H2, N2

first:
	// At least 4 bytes match at POS. 8 bytes at POS+1 win over 4 to 7 bytes
	// at POS.
	EOR  DATA, X1, X1
	EOR  HIGH, T1, T1
	ADD  $8, POS, P1
	CMP  $0, X1
	CSEL EQ, T1, X1, X1
	CSEL EQ, P1, POS, P1
	CCMP NE, X2, NEXT, $0
	BEQ  second
	RBIT X1, T1
	CLZ  T1, T1
	LSR  $3, T1, T1
	ADD  T1, P1, P1
	ADD  $2, POS, T1
	ADD  $3, POS, T2
	MOVH T1, (N1)
	MOVH T2, (N2)

length:
	// The match is from POS to P1, its source at C1. X1 = 0: it may be longer.
	SUB  C1, POS, DIST
	SUB  $1, DIST, DIST
	CBZ  X1, long
	SUB  POS, P1, LEN
	MOVD P1, POS
	JMP  matched

match:
	ADD LEN, POS, POS

matched:
	CMP  FAST, POS
	BGT  matchedLast
	SEARCH
	MATCH
	JMP  loop

matchedLast:
	MATCH
	JMP  more

secondOdd:
	MOVD H1, N1
	MOVD H2, N2

second:
	// a literal, then a match at POS+1
	EOR  NEXT, X2, X1
	EOR  HIGH, T2, T3
	ADD  $1, POS, P1
	ADD  $8, POS, T1
	CMP  $0, X1 // the flags are used until CCMP
	CSEL EQ, T3, X1, X2
	CSEL EQ, T1, P1, P1
	RBIT X2, T1
	CLZ  T1, T1
	LSR  $3, T1, T1
	ADD  T1, P1, P1
	LITERAL

	// Three positions are entered in the table. If the match has 8 bytes or
	// more, or reaches the end, the third is left out. For 8 bytes or more the
	// original enters POS+3 and POS+4 under the hashes of POS+2 and POS+3,
	// which is kept.
	LSR  $32, DATA, T1
	HASH(T1, T1)
	ADD  $4, POS, T3
	CINC EQ, POS, T2
	ADD  $2, T2, T4
	MOVH T4, (N1)
	ADD  $3, T2, T4
	MOVH T4, (N2)
	CCMP NE, P1, END, $0
	CSEL LE, T1, N2, T1
	CSEL LE, T3, T4, T3
	MOVH T3, (T1)
	ADD  $1, POS, POS
	MOVD X2, X1
	MOVD C2, C1
	JMP  length

long:
	ADD  SRC, C1, PREV
	ADD  SRC, POS, P1
	MOVD $8, LEN
	SUB  POS, END, T3
	ADD  $16, T3, T3
	MOVD $4128, T4
	CMP  T4, T3
	CSEL LT, T3, T4, T3 // limit of the length
	WORD $0x2518e3e0 // ptrue p0.b
	WORD $0x253516e1 // whilelt p1.b, x23, x21
	BPL  match

compare:
	WORD $0xa4174600 // ld1b { z0.b }, p1/z, [x16, x23]
	WORD $0xa4174541 // ld1b { z1.b }, p1/z, [x10, x23]
	WORD $0x2401a411 // cmpne p1.b, p1/z, z0.b, z1.b
	BNE  differ
	WORD $0x0430e3f7 // incb x23
	WORD $0x253516e1 // whilelt p1.b, x23, x21
	BMI  compare
	MOVD T3, LEN
	JMP  compared

differ:
	WORD $0x25904021 // brkb p1.b, p0/z, p1.b
	WORD $0x252c8837 // incp x23, p1.b

compared:
	CMP $258, LEN
	BLE match

	// Tokens of 258 bytes until at most 262 are left or the tokens run out.
	CODE
	ADD  $512, DIST, T4
	MOVD TOK, X1
	MOVD tokens_base+48(FP), T1
	MOVD maxToken+72(FP), T2
	ADD  T2<<2, T1, T2

repeat:
	MOVW.P T4, 4(TOK)
	ADD    $258, POS, POS
	SUB    $258, LEN, LEN
	CMP    T2, TOK
	BHS    counted
	CMP    $262, LEN
	BGT    repeat
	MOVD   $258, T1
	CMP    T1, LEN
	CSEL   GT, T1, LEN, LEN // drops up to 4 bytes, they are matched again
	CMP    $4, LEN
	BLT    counted
	ADD    LEN, POS, POS
	ADD    $254, LEN, T4
	ADD    T4, DIST, T1
	MOVW   T1, (TOK)
	COUNT(0, T4)
	SUB    X1, TOK, X2
	ADD    $4, TOK, TOK
	JMP    counted2

counted:
	SUB X1, TOK, X2

counted2:
	// X2/4 tokens of length 258; TOK-X1 bytes of tokens with this distance
	MOVWU 2048(HL), T1
	ADD   X2>>2, T1, T1
	MOVW  T1, 2048(HL)
	SUB   X1, TOK, X1
	ADD   T3<<2, HL, T1
	MOVWU -124(T1), T2
	ADD   X1>>2, T2, T2
	MOVW  T2, -124(T1)

	// enter the positions 8 and 6 bytes before the end of the match
	SUB  $8, POS, T1
	SUB  $6, POS, T2
	MOVD (SRC)(T1), T3
	LSR  $16, T3, T4
	HASH(T3, T3)
	HASH(T4, T4)
	MOVH T1, (T3)
	MOVH T2, (T4)
	CMP  END, POS
	BLT  refill
	JMP  done
