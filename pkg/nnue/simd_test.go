// Copyright (C) 2025 Tecu23
// Port of Koivisto evaluation, licensed under GNU GPL v3

package nnue

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

// randomInt16s returns HiddenSize values over the full int16 range, so the
// kernels are checked on negative values and on wrap-around.
func randomInt16s(rng *rand.Rand) []int16 {
	out := make([]int16, HiddenSize)
	for i := range out {
		out[i] = int16(rng.Uint32())
	}
	return out
}

func TestAddWeightsToAccumulatorASM(t *testing.T) {
	tests := map[string]struct {
		add  bool
		sign int16
	}{
		"add":      {add: true, sign: 1},
		"subtract": {add: false, sign: -1},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			rng := rand.New(rand.NewSource(1))
			src, weights := randomInt16s(rng), randomInt16s(rng)
			want := make([]int16, HiddenSize)
			for i := range want {
				want[i] = src[i] + tc.sign*weights[i]
			}
			got := make([]int16, HiddenSize)

			// Act
			addWeightsToAccumulatorASM(tc.add, src, got, weights)

			// Assert
			assert.Equal(t, want, got)
		})
	}
}

func TestSetUnsetPieceASM(t *testing.T) {
	// Arrange
	rng := rand.New(rand.NewSource(2))
	input, set, unset := randomInt16s(rng), randomInt16s(rng), randomInt16s(rng)
	want := make([]int16, HiddenSize)
	for i := range want {
		want[i] = input[i] + set[i] - unset[i]
	}
	got := make([]int16, HiddenSize)

	// Act
	setUnsetPieceASM(input, got, set, unset)

	// Assert
	assert.Equal(t, want, got)
}

func TestSetUnsetUnsetPieceASM(t *testing.T) {
	// Arrange
	rng := rand.New(rand.NewSource(3))
	input, set := randomInt16s(rng), randomInt16s(rng)
	unset1, unset2 := randomInt16s(rng), randomInt16s(rng)
	want := make([]int16, HiddenSize)
	for i := range want {
		want[i] = input[i] + set[i] - unset1[i] - unset2[i]
	}
	got := make([]int16, HiddenSize)

	// Act
	setUnsetUnsetPieceASM(input, got, set, unset1, unset2)

	// Assert
	assert.Equal(t, want, got)
}

func TestComputeScoreASM(t *testing.T) {
	// Arrange
	rng := rand.New(rand.NewSource(4))
	active, inactive := randomInt16s(rng), randomInt16s(rng)
	weights := append(randomInt16s(rng), randomInt16s(rng)...)
	bias := int32(rng.Uint32())
	want := bias
	for i := range HiddenSize {
		want += int32(max(active[i], 0)) * int32(weights[i])
		want += int32(max(inactive[i], 0)) * int32(weights[HiddenSize+i])
	}

	// Act
	got := computeScoreASM(active, inactive, weights, bias)

	// Assert
	assert.Equal(t, want, got)
}
