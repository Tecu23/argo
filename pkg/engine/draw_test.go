// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/Tecu23/argov2/internal/types"
	"github.com/Tecu23/argov2/pkg/board"
)

// White is a rook down and about to be mated, but Qh5+ Kg8 Qe8+ Kh7 is a
// perpetual check: both king moves are forced.
const perpetualCheck = "4Q3/6pk/8/8/8/8/rq6/7K w - - 0 1"

func TestSearchScoresRepetitionAsDraw(t *testing.T) {
	// Act
	_, result := searchFEN(t, perpetualCheck, LimitsType{Depth: 6})

	// Assert
	require.NotEmpty(t, result.MainLine)
	assert.Equal(t, "e8h5", result.MainLine[0].String())
	assert.Zero(t, result.Score.Centipawns)
}

func TestSearchSeesRepetitionOfGameHistory(t *testing.T) {
	// Arrange
	// The game has gone Qh5+ Kg8. After Qe8+ Kh7 the first position of the
	// game is back on the board, two plies below the root.
	start, err := board.ParseFEN(perpetualCheck)
	require.NoError(t, err)
	afterCheck, ok := start.ParseMove("e8h5")
	require.True(t, ok)
	current, ok := afterCheck.ParseMove("h7g8")
	require.True(t, ok)
	e := NewEngine(NewOptions())

	// Act
	result := e.Search(context.Background(), SearchParams{
		Boards: []board.Board{start, afterCheck, current},
		Limits: LimitsType{Depth: 1},
	})

	// Assert
	require.NotEmpty(t, result.MainLine)
	assert.Equal(t, "h5e8", result.MainLine[0].String())
	assert.Zero(t, result.Score.Centipawns)
}

func TestSearchScoresFiftyMoveRuleAsDraw(t *testing.T) {
	// Arrange
	// White is a queen up, but any move is the hundredth half-move without a
	// capture or pawn move, and none of them is mate.
	const fen = "7k/8/8/8/8/8/8/KQ6 w - - 99 80"

	// Act
	_, result := searchFEN(t, fen, LimitsType{Depth: 4})

	// Assert
	require.NotEmpty(t, result.MainLine)
	assert.Zero(t, result.Score.Centipawns)
}
