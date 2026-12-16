// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package board

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tecu23/argov2/pkg/move"
)

func TestQuietPromotionsAreNotCaptures(t *testing.T) {
	tests := map[string]string{
		"white pawn": "8/4P3/8/8/8/8/8/K6k w - - 0 1",
		"black pawn": "K6k/8/8/8/8/8/4p3/8 b - - 0 1",
	}

	for name, fen := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			b, err := ParseFEN(fen)
			require.NoError(t, err)

			// Act
			promotions := promotionsOnly(b.GenerateMoves())

			// Assert
			require.Len(t, promotions, 4)
			for _, m := range promotions {
				assert.Falsef(t, m.IsCapture(), "%s is flagged as a capture", m)
			}
		})
	}
}

func promotionsOnly(moves []move.Move) []move.Move {
	var promotions []move.Move
	for _, m := range moves {
		if m.IsPromotion() {
			promotions = append(promotions, m)
		}
	}
	return promotions
}
