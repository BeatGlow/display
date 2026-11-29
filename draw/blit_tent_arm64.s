//go:build !purego

#include "textflag.h"
#include "go_asm.h"

// For p=channel*alpha, the reference result is p + floor(2*p/255).
// q=floor(p/255)=(p+1+(p>>8))>>8 for 0 <= p <= 65025.
// The low bit of floor(2*p/255) is set exactly when p-255*q >= 128.
TEXT ·tentExpandNRGBANEON(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD size+16(FP), R2
	MOVD $0x0707070703030303, R3 // broadcast each pixel's alpha
	VMOV R3, V16.D[0]
	MOVD $0xff000000ff000000, R3 // alpha bytes only
	VMOV R3, V17.D[0]
	MOVD $1, R3
	VDUP R3, V18.H8
	MOVD $128, R3
	VDUP R3, V19.H8
nrgba:
	VLD1.P 8(R1), [V0.B8]
	VTBL V16.B8, [V0.B16], V1.B8
	VORR V17.B8, V0.B8, V0.B8
	VUXTL V0.B8, V0.H8
	VUXTL V1.B8, V1.H8
	VMUL V1.H8, V0.H8, V0.H8 // p
	VUSHR $8, V0.H8, V2.H8
	VADD V0.H8, V2.H8, V2.H8
	VADD V18.H8, V2.H8, V2.H8
	VUSHR $8, V2.H8, V2.H8 // q
	VSHL $8, V2.H8, V3.H8
	VSUB V2.H8, V3.H8, V3.H8 // 255*q
	VSUB V3.H8, V0.H8, V4.H8
	VCMHS V19.H8, V4.H8, V4.H8
	VADD V2.H8, V0.H8, V0.H8
	VADD V2.H8, V0.H8, V0.H8
	VSUB V4.H8, V0.H8, V0.H8
	VUXTL V0.H4, V1.S4
	VUXTL2 V0.H8, V2.S4
	VUXTL V1.S2, V4.D2
	VUXTL2 V1.S4, V5.D2
	VUXTL V2.S2, V6.D2
	VUXTL2 V2.S4, V7.D2
	VUCVTF V4.D2, V4.D2
	VUCVTF V5.D2, V5.D2
	VUCVTF V6.D2, V6.D2
	VUCVTF V7.D2, V7.D2
	VST1.P [V4.D2, V5.D2, V6.D2, V7.D2], 64(R0)
	SUBS $2, R2
	BNE nrgba
	RET

TEXT ·tentExpandNEON(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD size+16(FP), R2
expand:
	FMOVS (R1), F4
	VUXTL V4.B8, V4.H8
	VSHL $8, V4.H8, V5.H8
	VORR V5.B16, V4.B16, V4.B16 // expand channels to 16 bits
	VUXTL V4.H4, V4.S4
	VUXTL V4.S2, V5.D2
	VUXTL2 V4.S4, V6.D2
	VUCVTF V5.D2, V5.D2
	VUCVTF V6.D2, V6.D2
	VST1.P [V5.D2, V6.D2], 32(R0)
	ADD $4, R1
	SUBS $1, R2
	BNE expand
	RET

TEXT ·tentHorizontalNEON(SB), NOSPLIT, $0-40
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD spans+16(FP), R2
	MOVD weights+24(FP), R3
	MOVD width+32(FP), R4

hcolumn:
	MOVD tentSpan_first(R2), R5
	ADD R5<<5, R1, R5
	MOVD tentSpan_start(R2), R6
	MOVD tentSpan_end(R2), R7
	SUB R6, R7, R7
	ADD R6<<3, R3, R6
	VEOR V0.B16, V0.B16, V0.B16 // red and green
	VEOR V1.B16, V1.B16, V1.B16 // blue and alpha
htap:
	VLD1.P 32(R5), [V5.D2, V6.D2]
	VLD1R (R6), [V7.D2]
	VFMUL V7.D2, V5.D2, V5.D2
	VFMUL V7.D2, V6.D2, V6.D2
	VFADD V5.D2, V0.D2, V0.D2
	VFADD V6.D2, V1.D2, V1.D2
	ADD $8, R6
	SUBS $1, R7
	BNE htap
	ADD $tentSpan_inverse, R2, R8
	VLD1R (R8), [V7.D2]
	VFMUL V7.D2, V0.D2, V0.D2
	VFMUL V7.D2, V1.D2, V1.D2
	VST1.P [V0.D2, V1.D2], 32(R0)
	ADD $tentSpan__size, R2
	SUBS $1, R4
	BNE hcolumn
	RET

TEXT ·tentVerticalNEON(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD rows+8(FP), R1
	MOVD weights+16(FP), R2
	MOVD taps+24(FP), R3
	MOVD width+32(FP), R4
	MOVD inverse+40(FP), R5
	VDUP R5, V16.D2
	MOVD $0x40efffe000000000, R5 // 65535.0
	VDUP R5, V17.D2
	MOVD $0x3fe0000000000000, R5 // 0.5
	VDUP R5, V18.D2
	VMOVI $255, V19.B16
	VUXTL V19.B8, V19.H8
	VUXTL V19.H4, V19.S4
	MOVD $0, R9 // byte offset of the current column

vcolumn:
	MOVD R1, R5
	MOVD R2, R6
	MOVD R3, R7
	VEOR V0.B16, V0.B16, V0.B16 // red and green
	VEOR V1.B16, V1.B16, V1.B16 // blue and alpha
vtap:
	MOVD.P 8(R5), R8
	ADD R9, R8, R8
	VLD1 (R8), [V2.D2, V3.D2]
	VLD1R (R6), [V4.D2]
	VFMUL V4.D2, V2.D2, V2.D2
	VFMUL V4.D2, V3.D2, V3.D2
	VFADD V2.D2, V0.D2, V0.D2
	VFADD V3.D2, V1.D2, V1.D2
	ADD $8, R6
	SUBS $1, R7
	BNE vtap
	VDUP V1.D[1], V2.D2 // broadcast alpha
	VFMIN V2.D2, V0.D2, V0.D2
	VFMIN V2.D2, V1.D2, V1.D2
	VFMUL V16.D2, V0.D2, V0.D2
	VFMUL V16.D2, V1.D2, V1.D2
	VFMUL V17.D2, V0.D2, V0.D2
	VFMUL V17.D2, V1.D2, V1.D2
	VFADD V18.D2, V0.D2, V0.D2
	VFADD V18.D2, V1.D2, V1.D2
	VFCVTZU V0.D2, V0.D2
	VFCVTZU V1.D2, V1.D2
	VUSHR $8, V0.D2, V0.D2
	VUSHR $8, V1.D2, V1.D2
	VXTN V0.D2, V0.S2
	VXTN2 V1.D2, V0.S4
	VUMIN V19.S4, V0.S4, V0.S4
	VXTN V0.S4, V0.H4
	VXTN V0.H8, V0.B8
	VMOV V0.D[0], R8
	MOVW.P R8, 4(R0)
	ADD $32, R9
	SUBS $1, R4
	BNE vcolumn
	RET
