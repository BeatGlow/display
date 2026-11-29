#include "textflag.h"

// fillSIMD fills the largest multiple-of-16 prefix with the repeated pattern.
// Four paired vector stores write each 128-byte block.
TEXT ·fillSIMD(SB), NOSPLIT, $0-40
	MOVD dst_len+8(FP), R1
	AND $-16, R1, R1
	MOVD R1, ret+32(FP)
	CBZ R1, done

	MOVD dst_base+0(FP), R0
	MOVD pattern+24(FP), R2
	VDUP R2, V0.D2
	CMP $128, R1
	BLT tail

	CMP $1024, R1
	BLT loop
	AND $15, R0, R3
	CBZ R3, loop

	// Fill both ends with the original pattern. Align the interior stores
	// and rotate the pattern so their overlapping bytes have the same phase.
	VST1 [V0.B16], (R0)
	SUB $16, R1
	ADD R1, R0, R4
	VST1 [V0.B16], (R4)
	MOVD $16, R4
	SUB R3, R4, R3
	ADD R3, R0
	LSL $3, R3
	ROR R3, R2, R2
	VDUP R2, V0.D2

loop:
	FSTPQ (F0, F0), (R0)
	FSTPQ (F0, F0), 32(R0)
	FSTPQ (F0, F0), 64(R0)
	FSTPQ (F0, F0), 96(R0)
	ADD $128, R0
	SUB $128, R1
	CMP $128, R1
	BGE loop

// R1 is a multiple of 16 below 128. Only store the blocks present.
tail:
	TBZ $6, R1, tail32
	FSTPQ (F0, F0), (R0)
	FSTPQ (F0, F0), 32(R0)
	ADD $64, R0

tail32:
	TBZ $5, R1, tail16
	FSTPQ.P (F0, F0), 32(R0)

tail16:
	TBZ $4, R1, done
	VST1 [V0.B16], (R0)

done:
	RET
