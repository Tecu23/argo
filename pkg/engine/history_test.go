// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Tecu23/argov2/internal/history"
	. "github.com/Tecu23/argov2/internal/types"
	"github.com/Tecu23/argov2/pkg/color"
	. "github.com/Tecu23/argov2/pkg/constants"
)

func TestSearchRecordsHistoryForTheSideThatMoved(t *testing.T) {
	// Arrange
	// At depth 2 from the start position only Black's replies go through the
	// main search, so every history update belongs to a black move.

	// Act
	e, _ := searchFEN(t, StartPosition, LimitsType{Depth: 2})

	// Assert
	assert.Zero(t, historyTotal(e.historyTable, color.WHITE))
	assert.Positive(t, historyTotal(e.historyTable, color.BLACK))
}

func historyTotal(table *history.HistoryTable, side color.Color) int {
	total := 0
	for from := 0; from < 64; from++ {
		for to := 0; to < 64; to++ {
			total += table.Get(side, from, to)
		}
	}
	return total
}
