// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tecu23/argov2/internal/hash"
	. "github.com/Tecu23/argov2/internal/types"
	"github.com/Tecu23/argov2/pkg/attacks"
	"github.com/Tecu23/argov2/pkg/board"
	"github.com/Tecu23/argov2/pkg/constants"
	"github.com/Tecu23/argov2/pkg/nnue"
	"github.com/Tecu23/argov2/pkg/util"
)

func init() {
	attacks.InitPawnAttacks()
	attacks.InitKnightAttacks()
	attacks.InitKingAttacks()
	attacks.InitSliderPiecesAttacks(constants.Bishop)
	attacks.InitSliderPiecesAttacks(constants.Rook)

	util.InitFen2Sq()

	hash.Init()

	if err := nnue.InitializeNNUE(); err != nil {
		panic(err)
	}
}

// searchFEN searches the position with a new engine and returns both, so a
// test can also look at what the search left in the engine.
func searchFEN(t *testing.T, fen string, limits LimitsType) (*Engine, SearchInfo) {
	t.Helper()

	b, err := board.ParseFEN(fen)
	require.NoError(t, err)

	e := NewEngine(NewOptions())
	result := e.Search(
		context.Background(),
		SearchParams{Boards: []board.Board{b}, Limits: limits},
	)

	return e, result
}
