// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/Tecu23/argov2/internal/types"
	. "github.com/Tecu23/argov2/pkg/constants"
	"github.com/Tecu23/argov2/pkg/move"
)

func TestSearchReportsFinishedIterationsToTimeManager(t *testing.T) {
	// Arrange
	// A clock makes the time manager track the best move of each iteration it
	// is told about. The depth limit ends the search long before the clock.
	limits := LimitsType{WhiteTime: 60_000, BlackTime: 60_000, Depth: 4}

	// Act
	e, _ := searchFEN(t, StartPosition, limits)

	// Assert
	assert.NotEqual(t, move.NoMove, e.timeManager.lastBestMove)
}
