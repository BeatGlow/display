//go:build !purego

#include "textflag.h"

// q is the lower replicated level: (v - (v >> (shift + repeat))) >> shift.
// Round q up when (rank+1)*step <= (v - expand(q))*256.
#define QUANT_RGB(IN, OUT, SHIFT, REPEAT, SUM, STEP, MASK) \
	VUXTL IN.B8, V20.H8; \
	VUSHR $SUM, V20.H8, V21.H8; \
	VSUB V21.H8, V20.H8, V21.H8; \
	VUSHR $SHIFT, V21.H8, V21.H8; \
	VSHL $SHIFT, V21.H8, V22.H8; \
	VUSHR $REPEAT, V21.H8, V23.H8; \
	VORR V23.B16, V22.B16, V22.B16; \
	VSUB V22.H8, V20.H8, V22.H8; \
	VAND MASK.B16, V21.B16, V23.B16; \
	VCMEQ MASK.H8, V23.H8, V23.H8; \
	VSUB V23.H8, STEP.H8, V23.H8; \
	VMUL V31.H8, V23.H8, V23.H8; \
	VSHL $8, V22.H8, V22.H8; \
	VCMHS V23.H8, V22.H8, V23.H8; \
	VSUB V23.H8, V21.H8, OUT.H8

TEXT ·blitRGBNEON(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD ranks+16(FP), R2
	MOVD pixels+24(FP), R3
	MOVD phase+32(FP), R4
	MOVD flags+40(FP), R5
	MOVD $1, R7 // rank comparison bias
	VDUP R7, V26.H8
	MOVD $8, R7 // base 5-bit step
	VDUP R7, V27.H8
	MOVD $4, R7 // base 6-bit step
	VDUP R7, V28.H8
	MOVD $3, R7 // 5-bit replication mask
	VDUP R7, V29.H8
	MOVD $15, R7 // 6-bit replication mask
	VDUP R7, V30.H8

rgbloop:
	AND $63, R4, R6
	ADD R2, R6, R6
	VLD1 (R6), [V31.B8]
	VUXTL V31.B8, V31.H8
	VADD V26.H8, V31.H8, V31.H8
	VLD4.P 32(R1), [V4.B8, V5.B8, V6.B8, V7.B8]
	QUANT_RGB(V4, V8, 3, 2, 5, V27, V29)
	QUANT_RGB(V6, V10, 3, 2, 5, V27, V29)
	TBZ $1, R5, rgborder
	VMOV V8.B16, V11.B16
	VMOV V10.B16, V8.B16
	VMOV V11.B16, V10.B16
rgborder:
	TBZ $0, R5, green5
	QUANT_RGB(V5, V9, 2, 4, 6, V28, V30)
	VSHL $11, V8.H8, V8.H8
	B merge
green5:
	QUANT_RGB(V5, V9, 3, 2, 5, V27, V29)
	VSHL $10, V8.H8, V8.H8
merge:
	VSHL $5, V9.H8, V9.H8
	VORR V9.B16, V8.B16, V8.B16
	VORR V10.B16, V8.B16, V8.B16
	TBZ $2, R5, rgbstore
	VREV16 V8.B16, V8.B16
rgbstore:
	VST1.P [V8.B16], 16(R0)
	ADD $8, R4
	SUBS $8, R3
	BNE rgbloop
	RET

TEXT ·blitGrayNEON(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD ranks+16(FP), R2
	MOVD pixels+24(FP), R3
	MOVD phase+32(FP), R4
	MOVD flags+40(FP), R5
	AND $255, R5, R7
	LSR $8, R5, R8
	VDUP R8, V25.B8
	MOVD $19595, R8 // red luma weight
	VDUP R8, V11.H8
	MOVD $38470, R8 // green luma weight
	VDUP R8, V12.H8
	MOVD $7471, R8 // blue luma weight
	VDUP R8, V13.H8
	MOVD $32768, R8 // luma rounding bias
	VDUP R8, V14.S4
	MOVD $0x8040201008040201, R8 // horizontal mono bits
	VMOV R8, V15.D[0]
	VMOVI $254, V16.B8 // largest mono threshold
	MOVD $1, R8 // rank comparison bias
	VDUP R8, V17.H8
	MOVD $17, R8 // Gray4 step
	VDUP R8, V18.H8

grayloop:
	VLD4.P 32(R1), [V4.B8, V5.B8, V6.B8, V7.B8]
	VUXTL V4.B8, V8.H8
	VUXTL V5.B8, V9.H8
	VUXTL V6.B8, V10.H8
	VUMULL V8.H4, V11.H4, V20.S4
	VUMULL2 V8.H8, V11.H8, V21.S4
	VUMLAL V9.H4, V12.H4, V20.S4
	VUMLAL2 V9.H8, V12.H8, V21.S4
	VUMLAL V10.H4, V13.H4, V20.S4
	VUMLAL2 V10.H8, V13.H8, V21.S4
	VADD V14.S4, V20.S4, V20.S4
	VADD V14.S4, V21.S4, V21.S4
	VSHRN $16, V20.S4, V22.H4
	VSHRN2 $16, V21.S4, V22.H8
	AND $63, R4, R6
	ADD R2, R6, R6
	VLD1 (R6), [V23.B8]
	CMP $4, R7
	BEQ gray4quant

	// Mono lights when the gray value exceeds the rank. White always lights.
	VUMIN V16.B8, V23.B8, V23.B8
	VXTN V22.H8, V22.B8
	VCMHI V23.B8, V22.B8, V22.B8
	CMP $2, R7
	BEQ monovertical
	VAND V15.B8, V22.B8, V22.B8
	VADDV V22.B8, V22
	VMOV V22.D[0], R8
	MOVB.P R8, 1(R0)
	B graynext

monovertical:
	VLD1 (R0), [V24.B8]
	VBIC V25.B8, V24.B8, V24.B8
	VAND V25.B8, V22.B8, V22.B8
	VORR V24.B8, V22.B8, V22.B8
	VST1.P [V22.B8], 8(R0)
	B graynext

gray4quant:
	// Gray4 expands q to q*17, so its step is constant.
	VUSHR $4, V22.H8, V24.H8
	VSUB V24.H8, V22.H8, V24.H8
	VUSHR $4, V24.H8, V24.H8
	VSHL $4, V24.H8, V20.H8
	VADD V24.H8, V20.H8, V20.H8
	VSUB V20.H8, V22.H8, V22.H8
	VSHL $8, V22.H8, V22.H8
	VUXTL V23.B8, V23.H8
	VADD V17.H8, V23.H8, V23.H8
	VMUL V18.H8, V23.H8, V23.H8
	VCMHS V23.H8, V22.H8, V22.H8
	VSUB V22.H8, V24.H8, V24.H8
	VXTN V24.H8, V24.B8
	VUZP1 V24.B8, V24.B8, V22.B8
	VUZP2 V24.B8, V24.B8, V23.B8
	VSHL $4, V22.B8, V22.B8
	VORR V23.B8, V22.B8, V22.B8
	VMOV V22.D[0], R8
	MOVW.P R8, 4(R0)

graynext:
	ADD $8, R4
	SUBS $8, R3
	BNE grayloop
	RET
