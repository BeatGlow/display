//go:build !purego

#include "textflag.h"
#include "go_asm.h"

DATA nrgbaAlphaSSE2<>+0(SB)/8, $0x00ff000000000000 // alpha word only
DATA nrgbaAlphaSSE2<>+8(SB)/8, $0x00ff000000000000
GLOBL nrgbaAlphaSSE2<>(SB), RODATA|NOPTR, $16

// For p=channel*alpha, the reference result is p + floor(2*p/255).
// q=floor(p/255)=(p+1+(p>>8))>>8 for 0 <= p <= 65025.
// The low bit of floor(2*p/255) is set exactly when p-255*q >= 128.
TEXT ·tentExpandNRGBASSE2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ size+16(FP), CX
	PXOR X15, X15
	MOVOU nrgbaAlphaSSE2<>(SB), X14
	PCMPEQW X13, X13
	PSRLW $15, X13 // one per lane
	PCMPEQW X12, X12
	PSRLW $9, X12 // compare remainders with 127
nrgba:
	MOVQ (SI), X0
	PUNPCKLBW X15, X0
	MOVOA X0, X1
	PSHUFLW $255, X1, X1 // pixel 0 alpha
	PSHUFHW $255, X1, X1 // pixel 1 alpha
	POR X14, X0
	PMULLW X1, X0 // p
	MOVOA X0, X2
	PSRLW $8, X2
	PADDW X0, X2
	PADDW X13, X2
	PSRLW $8, X2 // q
	MOVOA X2, X3
	PSLLW $8, X3
	PSUBW X2, X3 // 255*q
	MOVOA X0, X4
	PSUBW X3, X4
	PCMPGTW X12, X4
	PADDW X2, X0
	PADDW X2, X0
	PSUBW X4, X0
	MOVOA X0, X1
	PUNPCKLWL X15, X0
	PUNPCKHWL X15, X1
	CVTPL2PD X0, X2
	CVTPL2PD X1, X3
	PSRLDQ $8, X0
	PSRLDQ $8, X1
	CVTPL2PD X0, X4
	CVTPL2PD X1, X5
	MOVOU X2, (DI)
	MOVOU X4, 16(DI)
	MOVOU X3, 32(DI)
	MOVOU X5, 48(DI)
	ADDQ $8, SI
	ADDQ $64, DI
	SUBQ $2, CX
	JNZ nrgba
	RET

TEXT ·tentExpandSSE2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ size+16(FP), CX
	PXOR X15, X15
expand:
	MOVL (SI), AX
	MOVD AX, X4
	PUNPCKLBW X15, X4
	MOVOA X4, X5
	PSLLW $8, X5
	POR X5, X4 // expand channels to 16 bits
	PUNPCKLWL X15, X4
	CVTPL2PD X4, X5
	PSRLDQ $8, X4
	CVTPL2PD X4, X6
	MOVOU X5, (DI)
	MOVOU X6, 16(DI)
	ADDQ $4, SI
	ADDQ $32, DI
	DECQ CX
	JNZ expand
	RET

TEXT ·tentHorizontalSSE2(SB), NOSPLIT, $0-40
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ spans+16(FP), DX
	MOVQ weights+24(FP), CX
	MOVQ width+32(FP), R8

hcolumn:
	MOVQ tentSpan_first(DX), R9
	SHLQ $5, R9
	ADDQ SI, R9
	MOVQ tentSpan_start(DX), R10
	MOVQ tentSpan_end(DX), R11
	SUBQ R10, R11
	LEAQ (CX)(R10*8), R10
	XORPD X0, X0 // red and green
	XORPD X1, X1 // blue and alpha
htap:
	MOVOU (R9), X5
	MOVOU 16(R9), X6
	MOVSD (R10), X7
	UNPCKLPD X7, X7
	MULPD X7, X5
	MULPD X7, X6
	ADDPD X5, X0
	ADDPD X6, X1
	ADDQ $32, R9
	ADDQ $8, R10
	DECQ R11
	JNZ htap
	MOVSD tentSpan_inverse(DX), X7
	UNPCKLPD X7, X7
	MULPD X7, X0
	MULPD X7, X1
	MOVOU X0, (DI)
	MOVOU X1, 16(DI)
	ADDQ $32, DI
	ADDQ $tentSpan__size, DX
	DECQ R8
	JNZ hcolumn
	RET

DATA scale16<>+0(SB)/8, $0x40efffe000000000 // 65535.0
DATA scale16<>+8(SB)/8, $0x40efffe000000000
GLOBL scale16<>(SB), RODATA|NOPTR, $16
DATA round16<>+0(SB)/8, $0x3fe0000000000000 // 0.5
DATA round16<>+8(SB)/8, $0x3fe0000000000000
GLOBL round16<>(SB), RODATA|NOPTR, $16

TEXT ·tentVerticalSSE2(SB), NOSPLIT, $0-48
	MOVQ dst+0(FP), DI
	MOVQ rows+8(FP), SI
	MOVQ weights+16(FP), DX
	MOVQ taps+24(FP), CX
	MOVQ width+32(FP), R8
	MOVSD inverse+40(FP), X13
	UNPCKLPD X13, X13
	MOVOU scale16<>(SB), X14
	MOVOU round16<>(SB), X15
	XORQ R9, R9 // byte offset of the current column

vcolumn:
	MOVQ SI, R10
	MOVQ DX, R11
	MOVQ CX, AX
	XORPD X0, X0 // red and green
	XORPD X1, X1 // blue and alpha
vtap:
	MOVQ (R10), R12
	MOVOU (R12)(R9*1), X2
	MOVOU 16(R12)(R9*1), X3
	MOVSD (R11), X4
	UNPCKLPD X4, X4
	MULPD X4, X2
	MULPD X4, X3
	ADDPD X2, X0
	ADDPD X3, X1
	ADDQ $8, R10
	ADDQ $8, R11
	DECQ AX
	JNZ vtap
	MOVOA X1, X2
	SHUFPD $3, X2, X2 // broadcast alpha
	MINPD X2, X0
	MINPD X2, X1
	MULPD X13, X0
	MULPD X13, X1
	MULPD X14, X0
	MULPD X14, X1
	ADDPD X15, X0
	ADDPD X15, X1
	CVTTPD2PL X0, X0
	CVTTPD2PL X1, X1
	PUNPCKLQDQ X1, X0
	PSRLL $8, X0
	PACKSSLW X0, X0
	PACKUSWB X0, X0
	MOVL X0, (DI)
	ADDQ $4, DI
	ADDQ $32, R9
	DECQ R8
	JNZ vcolumn
	RET
