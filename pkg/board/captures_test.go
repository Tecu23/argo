// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package board

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tecu23/argov2/pkg/move"
)

func TestGenerateCapturesFindsEveryCapture(t *testing.T) {
	tests := map[string]string{
		"kiwipete, white to move":  "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"kiwipete, black to move":  "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R b KQkq - 0 1",
		"pawn with two captures":   "4k3/8/8/3q1r2/4P3/8/8/4K3 w - - 0 1",
		"queen with four captures": "4k3/8/1p3p2/8/3Q4/8/1p3p2/4K3 w - - 0 1",
		"promotion capture":        "rn2k3/P7/8/8/8/8/8/4K3 w - - 0 1",
		"en passant":               "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
	}

	for name, fen := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			b, err := ParseFEN(fen)
			require.NoError(t, err)
			want := capturesOnly(b.GenerateMoves())
			require.NotEmpty(t, want)

			// Act
			got := b.GenerateCaptures()

			// Assert
			assert.ElementsMatch(t, want, got)
		})
	}
}

func capturesOnly(moves []move.Move) []move.Move {
	var captures []move.Move
	for _, m := range moves {
		if m.IsCapture() {
			captures = append(captures, m)
		}
	}
	return captures
}
