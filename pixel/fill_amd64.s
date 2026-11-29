#include "textflag.h"

// fillSIMD fills the largest multiple-of-16 prefix with the repeated pattern.
// The SSE2 loop writes 128 bytes per iteration.
TEXT ·fillSIMD(SB), NOSPLIT, $0-40
	MOVQ dst_len+8(FP), BX
	ANDQ $-16, BX
	MOVQ BX, ret+32(FP)
	JZ done

	MOVQ dst_base+0(FP), AX
	MOVQ pattern+24(FP), X0
	PUNPCKLQDQ X0, X0
	CMPQ BX, $32
	JL store16
	CMPQ BX, $128
	JL tail64

	CMPQ BX, $1024
	JL loop
	MOVQ AX, CX
	NEGQ CX
	ANDQ $15, CX
	JZ loop

	// Fill both ends in their original phase and align the interior.
	MOVOU X0, (AX)
	SUBQ $16, BX
	MOVOU X0, (AX)(BX*1)
	ADDQ CX, AX
	SHLQ $3, CX
	MOVQ pattern+24(FP), DX
	RORQ CX, DX
	MOVQ DX, X0
	PUNPCKLQDQ X0, X0

loop:
	MOVOU X0, (AX)
	MOVOU X0, 16(AX)
	MOVOU X0, 32(AX)
	MOVOU X0, 48(AX)
	MOVOU X0, 64(AX)
	MOVOU X0, 80(AX)
	MOVOU X0, 96(AX)
	MOVOU X0, 112(AX)
	ADDQ $128, AX
	SUBQ $128, BX
	CMPQ BX, $128
	JGE loop

// BX holds fewer than 128 bytes and is still a multiple of 16.
tail64:
	TESTQ $64, BX
	JZ tail32
	MOVOU X0, (AX)
	MOVOU X0, 16(AX)
	MOVOU X0, 32(AX)
	MOVOU X0, 48(AX)
	ADDQ $64, AX

tail32:
	TESTQ $32, BX
	JZ tail16
	MOVOU X0, (AX)
	MOVOU X0, 16(AX)
	ADDQ $32, AX

tail16:
	TESTQ $16, BX
	JZ done

store16:
	MOVOU X0, (AX)

done:
	RET
