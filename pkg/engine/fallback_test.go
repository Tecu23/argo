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
	. "github.com/Tecu23/argov2/pkg/constants"
)

func TestSearchReturnsLegalMoveWhenStoppedBeforeFirstIteration(t *testing.T) {
	// Arrange
	b, err := board.ParseFEN(StartPosition)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e := NewEngine(NewOptions())

	// Act
	result := e.Search(ctx, SearchParams{Boards: []board.Board{b}})

	// Assert
	require.NotEmpty(t, result.MainLine)
	_, legal := b.ParseMove(result.MainLine[0].String())
	assert.True(t, legal)
}
