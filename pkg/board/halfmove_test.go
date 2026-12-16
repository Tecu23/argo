// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package board

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMakeMoveTracksHalfMoveClock(t *testing.T) {
	// White: king e1, rook h1, pawn e4. Black: king e8, pawn d5. Clock at 7.
	const fen = "4k3/8/8/3p4/4P3/8/8/4K2R w - - 7 20"

	tests := map[string]struct {
		move  string
		clock uint8
	}{
		"quiet piece move counts": {move: "h1h2", clock: 8},
		"pawn move restarts":      {move: "e4e5", clock: 0},
		"capture restarts":        {move: "e4d5", clock: 0},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			b, err := ParseFEN(fen)
			require.NoError(t, err)

			// Act
			after, ok := b.ParseMove(tt.move)

			// Assert
			require.True(t, ok)
			assert.Equal(t, tt.clock, after.HalfMoveClock)
		})
	}
}
