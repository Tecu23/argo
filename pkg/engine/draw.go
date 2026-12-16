// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package engine

import "github.com/Tecu23/argov2/pkg/board"

// isDraw reports whether the position being searched is drawn by the
// fifty-move rule, or repeats an earlier position of the game or of the
// current line. One repetition is enough: a line that can repeat once can
// repeat again.
func (e *Engine) isDraw(b *board.Board) bool {
	if b.HalfMoveClock >= 100 {
		// Checkmate on the hundredth half-move still wins
		return !b.IsCheckmate()
	}

	// e.positions ends with this position. Only positions since the last
	// capture or pawn move, with the same side to move, can be the same.
	last := len(e.positions) - 1
	for i := last - 4; i >= 0 && i >= last-int(b.HalfMoveClock); i -= 2 {
		if e.positions[i] == e.positions[last] {
			return true
		}
	}

	return false
}
