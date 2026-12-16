// Copyright (C) 2026 ArGO contributors
// Licensed under GNU GPL v3

package uci

import (
	"github.com/Tecu23/argov2/internal/hash"
	"github.com/Tecu23/argov2/pkg/attacks"
	"github.com/Tecu23/argov2/pkg/constants"
	"github.com/Tecu23/argov2/pkg/util"
	"testing"
)

func TestPositionRejectsMoveLeavingKingInCheck(t *testing.T) {
	attacks.InitPawnAttacks()
	attacks.InitKnightAttacks()
	attacks.InitKingAttacks()
	attacks.InitSliderPiecesAttacks(constants.Bishop)
	attacks.InitSliderPiecesAttacks(constants.Rook)
	util.InitFen2Sq()
	hash.Init()

	const fen = "4k3/8/8/8/8/8/3r4/4K3 w - - 0 1"
	protocol := New("ArGO", "", "", nil, nil)
	before := protocol.boards[0].Hash()
	if err := protocol.handle("position fen " + fen + " moves e1d1"); err == nil {
		t.Fatal("position accepted a move that exposes the king")
	}
	if len(protocol.boards) != 1 || protocol.boards[0].Hash() != before {
		t.Fatal("rejected position changed the existing board")
	}
	if err := protocol.handle("position fen " + fen + " moves e1d2"); err != nil {
		t.Fatalf("position rejected a legal king capture: %v", err)
	}
	if len(protocol.boards) != 2 {
		t.Fatalf("board history has %d states, want 2", len(protocol.boards))
	}
}
