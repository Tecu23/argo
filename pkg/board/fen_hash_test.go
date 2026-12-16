// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package board

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/Tecu23/argov2/pkg/constants"
)

func TestParseFENHashCoversWholePosition(t *testing.T) {
	tests := map[string]struct {
		fen      string
		otherFEN string
	}{
		"side to move": {
			fen:      "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			otherFEN: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
		},
		"castling rights": {
			fen:      "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			otherFEN: "r3k2r/8/8/8/8/8/8/R3K2R w - - 0 1",
		},
		"en passant square": {
			fen:      "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
			otherFEN: "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			b, err := ParseFEN(tt.fen)
			require.NoError(t, err)
			other, err := ParseFEN(tt.otherFEN)
			require.NoError(t, err)

			// Assert
			assert.NotEqual(t, b.Hash(), other.Hash())
		})
	}
}

func TestParseFENHashMatchesPositionReachedByMoves(t *testing.T) {
	// Arrange
	start, err := ParseFEN(StartPosition)
	require.NoError(t, err)
	want, err := ParseFEN("rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1")
	require.NoError(t, err)

	// Act
	got, ok := start.ParseMove("e2e4")

	// Assert
	require.True(t, ok)
	assert.Equal(t, want.Hash(), got.Hash())
}
