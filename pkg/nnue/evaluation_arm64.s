// Copyright (C) 2025 Tecu23
// Port of Koivisto evaluation, licensed under GNU GPL v3

// File: evaluation_arm64.s
//
// NEON version of the output layer. The Go assembler has no mnemonics for the
// signed max and the signed widening multiply-add, so those are emitted as
// WORD directives with the instruction in the comment. The registers in each
// encoding are fixed: change the WORD when changing a register.
#include "textflag.h"

// func computeScoreASM(accActive, accInactive []int16, hiddenWeights []int16, hiddenBias int32) int32
// sum = hiddenBias
//     + sum(max(accActive[i], 0)   * hiddenWeights[i])
//     + sum(max(accInactive[i], 0) * hiddenWeights[len(accActive)+i])
// The sums wrap at 32 bits, as in the amd64 version. len(accActive) must be a
// multiple of 8; HiddenSize is 512.
TEXT ·computeScoreASM(SB), NOSPLIT, $0-84
	MOVD accActive_base+0(FP), R0
	MOVD accActive_len+8(FP), R4
	MOVD accInactive_base+24(FP), R1
	MOVD hiddenWeights_base+48(FP), R2
	MOVW hiddenBias+72(FP), R5

	// R3 = weights of the inactive side, len(accActive) int16 values further on
	ADD R4<<1, R2, R3

	VEOR V16.B16, V16.B16, V16.B16 // zero, for the ReLU
	VEOR V4.B16, V4.B16, V4.B16    // four int32x4 partial sums
	VEOR V5.B16, V5.B16, V5.B16
	VEOR V6.B16, V6.B16, V6.B16
	VEOR V7.B16, V7.B16, V7.B16

	CMP $8, R4
	BLT reduce

loop:
	VLD1.P 16(R0), [V0.H8] // accActive
	VLD1.P 16(R2), [V1.H8] // weights, active side
	VLD1.P 16(R1), [V2.H8] // accInactive
	VLD1.P 16(R3), [V3.H8] // weights, inactive side

	WORD $0x4e706400 // smax   v0.8h, v0.8h, v16.8h
	WORD $0x4e706442 // smax   v2.8h, v2.8h, v16.8h
	WORD $0x0e618004 // smlal  v4.4s, v0.4h, v1.4h
	WORD $0x4e618005 // smlal2 v5.4s, v0.8h, v1.8h
	WORD $0x0e638046 // smlal  v6.4s, v2.4h, v3.4h
	WORD $0x4e638047 // smlal2 v7.4s, v2.8h, v3.8h

	SUB $8, R4
	CMP $8, R4
	BGE loop

reduce:
	VADD  V5.S4, V4.S4, V4.S4
	VADD  V7.S4, V6.S4, V6.S4
	VADD  V6.S4, V4.S4, V4.S4
	VADDV V4.S4, V4
	VMOV  V4.S[0], R6
	ADDW  R6, R5
	MOVW  R5, ret+80(FP)
	RET
