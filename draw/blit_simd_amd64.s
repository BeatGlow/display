//go:build !purego

#include "textflag.h"

// Four pairs of signed PMADDWD coefficients. The green weights total
// 5702 + 32767 + 1, so neither coefficient overflows a signed word.
DATA lumaRG<>+0(SB)/8, $0x16464c8b16464c8b // R=19595, G=5702
DATA lumaRG<>+8(SB)/8, $0x16464c8b16464c8b
GLOBL lumaRG<>(SB), RODATA|NOPTR, $16
DATA lumaBG<>+0(SB)/8, $0x7fff1d2f7fff1d2f // B=7471, G=32767
DATA lumaBG<>+8(SB)/8, $0x7fff1d2f7fff1d2f
GLOBL lumaBG<>(SB), RODATA|NOPTR, $16
DATA nibbleWeights<>+0(SB)/8, $0x0001001000010010 // high/low nibble factors
DATA nibbleWeights<>+8(SB)/8, $0x0001001000010010
GLOBL nibbleWeights<>(SB), RODATA|NOPTR, $16

TEXT ·blitGraySSE2(SB), NOSPLIT, $0-48
	MOVQ dst+0(FP), DI
	MOVQ src+8(FP), SI
	MOVQ ranks+16(FP), DX
	MOVQ pixels+24(FP), CX
	MOVQ phase+32(FP), R8
	MOVQ flags+40(FP), R9
	// Dword mask 255, luma weights and bias, nibble weights, word constants.
	PCMPEQL X8, X8
	PSRLL $24, X8
	MOVOU lumaRG<>(SB), X9
	MOVOU lumaBG<>(SB), X10
	MOVL $32768, AX // luma rounding bias
	MOVD AX, X11
	PSHUFL $0, X11, X11
	MOVOU nibbleWeights<>(SB), X12
	PCMPEQW X13, X13
	PSRLW $15, X13
	PCMPEQW X14, X14
	PSRLW $8, X14
	PXOR X15, X15

grayloop:
	MOVOU (SI), X0
	MOVOU 16(SI), X1
	MOVOA X0, X2
	MOVOA X1, X3
	PAND X8, X2
	PAND X8, X3
	PACKSSLW X3, X2 // red
	MOVOA X0, X3
	MOVOA X1, X4
	PSRLL $8, X3
	PSRLL $8, X4
	PAND X8, X3
	PAND X8, X4
	PACKSSLW X4, X3 // green
	PSRLL $16, X0
	PSRLL $16, X1
	PAND X8, X0
	PAND X8, X1
	PACKSSLW X1, X0 // blue

	MOVOA X2, X5
	MOVOA X0, X6
	MOVOA X3, X7
	PUNPCKLWL X3, X5
	PUNPCKHWL X3, X2
	PUNPCKLWL X3, X6
	PUNPCKHWL X3, X0
	PUNPCKLWL X15, X7
	PUNPCKHWL X15, X3
	PMADDWL X9, X5
	PMADDWL X9, X2
	PMADDWL X10, X6
	PMADDWL X10, X0
	PADDL X6, X5
	PADDL X0, X2
	PADDL X7, X5
	PADDL X3, X2
	PADDL X11, X5
	PADDL X11, X2
	PSRLL $16, X5
	PSRLL $16, X2
	PACKSSLW X2, X5 // luma

	MOVQ R8, R10
	ANDQ $63, R10
	MOVQ (DX)(R10*1), X7
	PUNPCKLBW X15, X7 // ranks
	CMPQ R9, $4
	JEQ gray4quant

	// Mono lights when the gray value exceeds the rank. White always lights.
	MOVOA X5, X6
	PCMPEQW X14, X6
	PCMPGTW X7, X5
	POR X6, X5
	PACKSSWB X5, X5
	CMPQ R9, $1
	JNE monovertical
	PMOVMSKB X5, AX
	MOVB AX, (DI)
	INCQ DI
	JMP graynext

monovertical:
	MOVQ R9, R11
	SHRQ $8, R11
	IMULL $0x01010101, R11
	MOVD R11, X7
	PSHUFL $0, X7, X7
	MOVQ (DI), X6
	PAND X7, X5
	PANDN X6, X7
	POR X7, X5
	MOVQ X5, (DI)
	ADDQ $8, DI
	JMP graynext

gray4quant:
	// Gray4 expands q to q*17, so its step is constant.
	MOVOA X5, X6
	PSRLW $4, X6
	MOVOA X5, X4
	PSUBW X6, X4
	PSRLW $4, X4 // q
	MOVOA X4, X6
	PSLLW $4, X6
	PADDW X4, X6
	PSUBW X6, X5
	PSLLW $8, X5 // (value - expand(q))*256
	PADDW X13, X7
	MOVOA X7, X6
	PSLLW $4, X6
	PADDW X6, X7 // (rank+1)*17
	PCMPGTW X5, X7
	PCMPEQW X15, X7
	PSUBW X7, X4
	PMADDWL X12, X4
	PACKSSLW X4, X4
	PACKUSWB X4, X4
	MOVL X4, (DI)
	ADDQ $4, DI

graynext:
	ADDQ $32, SI
	ADDQ $8, R8
	SUBQ $8, CX
	JNZ grayloop
	RET
