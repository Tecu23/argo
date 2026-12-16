// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/Tecu23/argov2/internal/types"
)

func TestSearchReportsMateDistance(t *testing.T) {
	tests := map[string]struct {
		fen      string
		bestMove string
		mateIn   int
	}{
		"mate in one": {
			fen:      "6k1/5ppp/8/8/8/8/8/R6K w - - 0 1",
			bestMove: "a1a8",
			mateIn:   1,
		},
		"mate in two": {
			fen:      "kbK5/pp6/1P6/8/8/8/8/R7 w - - 0 1",
			bestMove: "a1a6",
			mateIn:   2,
		},
		"mated in one": {
			fen:      "k7/8/1K6/8/8/8/8/7R b - - 0 1",
			bestMove: "a8b8",
			mateIn:   -1,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			_, result := searchFEN(t, tt.fen, LimitsType{Depth: 6})

			// Assert
			require.NotEmpty(t, result.MainLine)
			assert.Equal(t, tt.bestMove, result.MainLine[0].String())
			assert.Equal(t, tt.mateIn, result.Score.Mate)
		})
	}
}

func TestSearchDefendsMateInOne(t *testing.T) {
	// Arrange
	// White threatens Qxf7#. These are the only moves that stop it.
	const fen = "r1bqkbnr/pppp1ppp/2n5/4p2Q/2B1P3/8/PPPP1PPP/RNB1K1NR b KQkq - 3 3"
	defences := []string{"g7g6", "d8e7", "d8f6", "g8h6"}

	// Act
	_, result := searchFEN(t, fen, LimitsType{Depth: 6})

	// Assert
	require.NotEmpty(t, result.MainLine)
	assert.Contains(t, defences, result.MainLine[0].String())
}
