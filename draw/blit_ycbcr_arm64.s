//go:build !purego

#include "textflag.h"

// Store pairs of expanded pixels with the same channel layout as the
// horizontal tent kernel. RG and BA each hold two interleaved pairs.
#define YCBCR_STORE2(RG, BA) \
	VUXTL RG.S2, V20.D2; \
	VUXTL BA.S2, V21.D2; \
	VUXTL2 RG.S4, V22.D2; \
	VUXTL2 BA.S4, V23.D2; \
	VUCVTF V20.D2, V20.D2; \
	VUCVTF V21.D2, V21.D2; \
	VUCVTF V22.D2, V22.D2; \
	VUCVTF V23.D2, V23.D2; \
	VST1.P [V20.D2, V21.D2, V22.D2, V23.D2], 64(R0)

// The scalar conversion shifts before clamping, and expands to 16 bits.
#define YCBCR_CLAMP(CHANNEL) \
	VSSHR $8, CHANNEL.S4, CHANNEL.S4; \
	VSMAX V29.S4, CHANNEL.S4, CHANNEL.S4; \
	VSMIN V30.S4, CHANNEL.S4, CHANNEL.S4

// V4, V5 and V6 hold four luma, Cb and Cr samples, respectively.
#define YCBCR_CONVERT4 \
	VMUL V24.S4, V4.S4, V8.S4; \
	VMOV V8.B16, V9.B16; \
	VMOV V8.B16, V10.B16; \
	VMLA V25.S4, V6.S4, V8.S4; \
	VMLS V26.S4, V5.S4, V9.S4; \
	VMLS V27.S4, V6.S4, V9.S4; \
	VMLA V28.S4, V5.S4, V10.S4; \
	YCBCR_CLAMP(V8); \
	YCBCR_CLAMP(V9); \
	YCBCR_CLAMP(V10); \
	VZIP1 V9.S4, V8.S4, V11.S4; \
	VZIP1 V30.S4, V10.S4, V12.S4; \
	VZIP2 V9.S4, V8.S4, V13.S4; \
	VZIP2 V30.S4, V10.S4, V14.S4; \
	YCBCR_STORE2(V11, V12); \
	YCBCR_STORE2(V13, V14)

TEXT ·tentExpandYCbCrNEON(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD y+8(FP), R1
	MOVD cb+16(FP), R2
	MOVD cr+24(FP), R3
	MOVD pixels+32(FP), R4
	MOVD chromaX+40(FP), R5
	MOVD $65793, R6 // luma factor 0x10101
	VDUP R6, V24.S4
	MOVD $91881, R6 // Cr to red
	VDUP R6, V25.S4
	MOVD $22554, R6 // Cb from green
	VDUP R6, V26.S4
	MOVD $46802, R6 // Cr from green
	VDUP R6, V27.S4
	MOVD $116130, R6 // Cb to blue
	VDUP R6, V28.S4
	VEOR V29.B16, V29.B16, V29.B16
	MOVD $65535, R6 // upper channel bound and opaque alpha
	VDUP R6, V30.S4
	MOVD $128, R6 // chroma midpoint
	VDUP R6, V31.H8

convert:
	CMP $4, R4
	BEQ tail4
	VLD1.P 8(R1), [V0.B8]
	CMP $1, R5
	BEQ chroma1
	CMP $2, R5
	BEQ chroma2
	MOVHU.P 2(R2), R6
	MOVHU.P 2(R3), R7
duplicate4:
	VMOV R6, V1.S[0]
	VMOV R7, V2.S[0]
	VZIP1 V1.B8, V1.B8, V1.B8
	VZIP1 V2.B8, V2.B8, V2.B8
	VZIP1 V1.H4, V1.H4, V1.H4
	VZIP1 V2.H4, V2.H4, V2.H4
	B expand
chroma2:
	FMOVS.P 4(R2), F1
	FMOVS.P 4(R3), F2
	VZIP1 V1.B8, V1.B8, V1.B8
	VZIP1 V2.B8, V2.B8, V2.B8
	B expand
chroma1:
	VLD1.P 8(R2), [V1.B8]
	VLD1.P 8(R3), [V2.B8]
expand:
	VUXTL V0.B8, V0.H8
	VUXTL V1.B8, V1.H8
	VUXTL V2.B8, V2.H8
	VSUB V31.H8, V1.H8, V1.H8
	VSUB V31.H8, V2.H8, V2.H8
	VUXTL V0.H4, V4.S4
	VSXTL V1.H4, V5.S4
	VSXTL V2.H4, V6.S4
	YCBCR_CONVERT4
	SUBS $4, R4
	BEQ done
	VUXTL2 V0.H8, V4.S4
	VSXTL2 V1.H8, V5.S4
	VSXTL2 V2.H8, V6.S4
	YCBCR_CONVERT4
	SUBS $4, R4
	BNE convert
done:
	RET
tail4:
	// A final 4:1 chroma group has four luma bytes and one byte per plane.
	FMOVS (R1), F0
	MOVBU (R2), R6
	MOVBU (R3), R7
	B duplicate4
