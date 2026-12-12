// Copyright (C) 2025 Tecu23
// Port of Koivisto evaluation, licensed under GNU GPL v3

// File: accumulator_arm64.s
//
// NEON versions of the accumulator updates. Each loop handles 8 int16 values
// (one 128-bit register) per iteration. The slice length must be a multiple
// of 8; HiddenSize is 512. Source and destination may be the same slice.
#include "textflag.h"

// func setUnsetPieceASM(input, output []int16, weightsSet, weightsUnset []int16)
// output = input + weightsSet - weightsUnset
TEXT ·setUnsetPieceASM(SB), NOSPLIT, $0-96
	MOVD input_base+0(FP), R0
	MOVD input_len+8(FP), R4
	MOVD output_base+24(FP), R1
	MOVD weightsSet_base+48(FP), R2
	MOVD weightsUnset_base+72(FP), R3

	CMP $8, R4
	BLT done

loop:
	VLD1.P 16(R0), [V0.H8]
	VLD1.P 16(R2), [V1.H8]
	VLD1.P 16(R3), [V2.H8]
	VADD   V1.H8, V0.H8, V0.H8
	VSUB   V2.H8, V0.H8, V0.H8
	VST1.P [V0.H8], 16(R1)

	SUB $8, R4
	CMP $8, R4
	BGE loop

done:
	RET

// func setUnsetUnsetPieceASM(input, output []int16, set, unset1, unset2 []int16)
// output = input + set - unset1 - unset2
TEXT ·setUnsetUnsetPieceASM(SB), NOSPLIT, $0-120
	MOVD input_base+0(FP), R0
	MOVD input_len+8(FP), R4
	MOVD output_base+24(FP), R1
	MOVD set_base+48(FP), R2
	MOVD unset1_base+72(FP), R3
	MOVD unset2_base+96(FP), R5

	CMP $8, R4
	BLT done

loop:
	VLD1.P 16(R0), [V0.H8]
	VLD1.P 16(R2), [V1.H8]
	VLD1.P 16(R3), [V2.H8]
	VLD1.P 16(R5), [V3.H8]
	VADD   V1.H8, V0.H8, V0.H8
	VSUB   V2.H8, V0.H8, V0.H8
	VSUB   V3.H8, V0.H8, V0.H8
	VST1.P [V0.H8], 16(R1)

	SUB $8, R4
	CMP $8, R4
	BGE loop

done:
	RET

// func addWeightsToAccumulatorASM(add bool, src, target, weights []int16)
// target = src + weights when add is true, src - weights otherwise
TEXT ·addWeightsToAccumulatorASM(SB), NOSPLIT, $0-80
	MOVBU add+0(FP), R4
	MOVD  src_base+8(FP), R0
	MOVD  src_len+16(FP), R3
	MOVD  target_base+32(FP), R1
	MOVD  weights_base+56(FP), R2

	CMP $8, R3
	BLT done
	CBZ R4, subtract_loop

add_loop:
	VLD1.P 16(R0), [V0.H8]
	VLD1.P 16(R2), [V1.H8]
	VADD   V1.H8, V0.H8, V0.H8
	VST1.P [V0.H8], 16(R1)

	SUB $8, R3
	CMP $8, R3
	BGE add_loop
	RET

subtract_loop:
	VLD1.P 16(R0), [V0.H8]
	VLD1.P 16(R2), [V1.H8]
	VSUB   V1.H8, V0.H8, V0.H8
	VST1.P [V0.H8], 16(R1)

	SUB $8, R3
	CMP $8, R3
	BGE subtract_loop

done:
	RET
