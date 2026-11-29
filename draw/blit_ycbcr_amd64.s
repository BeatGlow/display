//go:build !purego

#include "textflag.h"

// PMADDWL takes signed 16-bit coefficients. The conversion below adds or
// subtracts multiples of 65536 to restore the complete 32-bit coefficients.
DATA ycbcrRed<>+0(SB)/8, $0x66e9000066e90000   // [0, 26345]
DATA ycbcrRed<>+8(SB)/8, $0x66e9000066e90000
GLOBL ycbcrRed<>(SB), RODATA|NOPTR, $16

DATA ycbcrGreen<>+0(SB)/8, $0x492ea7e6492ea7e6 // [-22554, 18734]
DATA ycbcrGreen<>+8(SB)/8, $0x492ea7e6492ea7e6
GLOBL ycbcrGreen<>(SB), RODATA|NOPTR, $16

DATA ycbcrBlue<>+0(SB)/8, $0x0000c5a20000c5a2  // [-14942, 0]
DATA ycbcrBlue<>+8(SB)/8, $0x0000c5a20000c5a2
GLOBL ycbcrBlue<>(SB), RODATA|NOPTR, $16

#define YCBCR_STORE2(RG, BA) \
	CVTPL2PD RG, X5; \
	CVTPL2PD BA, X6; \
	MOVOU X5, (DI); \
	MOVOU X6, 16(DI); \
	PSRLDQ $8, RG; \
	PSRLDQ $8, BA; \
	CVTPL2PD RG, X5; \
	CVTPL2PD BA, X6; \
	MOVOU X5, 32(DI); \
	MOVOU X6, 48(DI); \
	ADDQ $64, DI

// Bias into the signed word range before saturating, then undo the bias.
#define YCBCR_CLAMP(CHANNEL) \
	PSRAL $8, CHANNEL; \
	PSUBL X12, CHANNEL; \
	PACKSSLW CHANNEL, CHANNEL; \
	PXOR X14, CHANNEL

// X3 holds four luma samples and X4 holds four signed [Cb, Cr] pairs.
#define YCBCR_CONVERT4 \
	MOVOA X4, X5; \
	PSLLL $17, X5; \
	MOVOA X4, X6; \
	PAND X11, X6; \
	MOVOA X4, X7; \
	MOVOU ycbcrRed<>(SB), X10; \
	PMADDWL X10, X7; \
	PADDL X6, X7; \
	MOVOA X4, X8; \
	MOVOU ycbcrGreen<>(SB), X10; \
	PMADDWL X10, X8; \
	PSUBL X6, X8; \
	MOVOA X4, X9; \
	MOVOU ycbcrBlue<>(SB), X10; \
	PMADDWL X10, X9; \
	PADDL X5, X9; \
	MOVOA X3, X5; \
	MOVOA X3, X6; \
	PSLLL $8, X5; \
	PSLLL $16, X6; \
	PADDL X5, X3; \
	PADDL X6, X3; \
	PADDL X3, X7; \
	PADDL X3, X8; \
	PADDL X3, X9; \
	YCBCR_CLAMP(X7); \
	YCBCR_CLAMP(X8); \
	YCBCR_CLAMP(X9); \
	PUNPCKLWL X8, X7; \
	PUNPCKLWL X13, X9; \
	MOVOA X7, X3; \
	MOVOA X9, X4; \
	PUNPCKLWL X15, X3; \
	PUNPCKLWL X15, X4; \
	PUNPCKHWL X15, X7; \
	PUNPCKHWL X15, X9; \
	YCBCR_STORE2(X3, X4); \
	YCBCR_STORE2(X7, X9)

TEXT ·tentExpandYCbCrSSE2(SB), NOSPLIT, $0-48
	MOVQ dst+0(FP), DI
	MOVQ y+8(FP), SI
	MOVQ cb+16(FP), DX
	MOVQ cr+24(FP), R8
	MOVQ pixels+32(FP), CX
	MOVQ chromaX+40(FP), R9
	PXOR X15, X15
	PCMPEQL X11, X11
	PSLLL $16, X11 // upper word mask
	MOVL $32768, AX
	MOVD AX, X12
	PSHUFL $0, X12, X12 // dword saturation bias
	PCMPEQW X13, X13    // opaque alpha
	MOVOA X13, X14
	PSLLW $15, X14      // word saturation bias

convert:
	CMPQ CX, $4
	JE tail4
	MOVQ (SI), X0
	ADDQ $8, SI
	CMPQ R9, $1
	JE chroma1
	CMPQ R9, $2
	JE chroma2
	MOVWLZX (DX), AX
	MOVD AX, X1
	MOVWLZX (R8), AX
	MOVD AX, X2
	ADDQ $2, DX
	ADDQ $2, R8
duplicate4:
	PUNPCKLBW X1, X1
	PUNPCKLBW X2, X2
	PUNPCKLWL X1, X1
	PUNPCKLWL X2, X2
	JMP expand
chroma2:
	MOVL (DX), AX
	MOVD AX, X1
	MOVL (R8), AX
	MOVD AX, X2
	ADDQ $4, DX
	ADDQ $4, R8
	PUNPCKLBW X1, X1
	PUNPCKLBW X2, X2
	JMP expand
chroma1:
	MOVQ (DX), X1
	MOVQ (R8), X2
	ADDQ $8, DX
	ADDQ $8, R8
expand:
	PUNPCKLBW X15, X0
	PUNPCKLBW X15, X1
	PUNPCKLBW X15, X2
	MOVOA X14, X10
	PSRLW $8, X10 // chroma midpoint
	PSUBW X10, X1
	PSUBW X10, X2
	MOVOA X0, X3
	MOVOA X1, X4
	PUNPCKLWL X15, X3
	PUNPCKLWL X2, X4
	YCBCR_CONVERT4
	SUBQ $4, CX
	JZ done
	MOVOA X0, X3
	MOVOA X1, X4
	PUNPCKHWL X15, X3
	PUNPCKHWL X2, X4
	YCBCR_CONVERT4
	SUBQ $4, CX
	JNZ convert
done:
	RET
tail4:
	// A final 4:1 chroma group has four luma bytes and one byte per plane.
	MOVL (SI), AX
	MOVD AX, X0
	MOVBLZX (DX), AX
	MOVD AX, X1
	MOVBLZX (R8), AX
	MOVD AX, X2
	JMP duplicate4
