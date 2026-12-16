// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/Tecu23/argov2/internal/types"
	"github.com/Tecu23/argov2/pkg/board"
)

// stopAfterPolls is a context that reports cancellation once the search has
// asked it a fixed number of times. Unlike a deadline, it stops the search at
// the same node on every run. onStop runs at the moment it first says stop.
type stopAfterPolls struct {
	context.Context
	polls  int
	onStop func()
}

func (c *stopAfterPolls) Err() error {
	c.polls--
	if c.polls > 0 {
		return nil
	}
	if c.polls == 0 {
		c.onStop()
	}
	return context.Canceled
}

func TestStoppedSearchStopsWritingToTranspositionTable(t *testing.T) {
	// Arrange
	b, err := board.ParseFEN("r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4")
	require.NoError(t, err)
	e := NewEngine(NewOptions())
	var entriesAtStop []TTEntry
	ctx := &stopAfterPolls{
		Context: context.Background(),
		polls:   1000,
		onStop:  func() { entriesAtStop = slices.Clone(e.tt.entries) },
	}

	// Act
	result := e.Search(ctx, SearchParams{Boards: []board.Board{b}})

	// Assert
	require.NotEmpty(t, result.MainLine, "the last finished iteration still gives a move")
	require.NotNil(t, entriesAtStop, "the search was stopped")
	assert.True(
		t,
		slices.Equal(entriesAtStop, e.tt.entries),
		"the transposition table changed after the search was told to stop",
	)
}
