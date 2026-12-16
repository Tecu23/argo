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

func TestSearchReportsEachFinishedDepthOnce(t *testing.T) {
	// Arrange
	b, err := board.ParseFEN(StartPosition)
	require.NoError(t, err)
	var reported []int
	e := NewEngine(NewOptions())

	// Act
	e.Search(context.Background(), SearchParams{
		Boards:   []board.Board{b},
		Limits:   LimitsType{Depth: 4},
		Progress: func(si SearchInfo) { reported = append(reported, si.Depth) },
	})

	// Assert
	assert.Equal(t, []int{1, 2, 3, 4}, reported)
}
