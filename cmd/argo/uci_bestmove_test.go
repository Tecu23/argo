// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEngineAnswersGoWhenThereIsNoLegalMove(t *testing.T) {
	tests := map[string]string{
		"checkmated": "R5k1/5ppp/8/8/8/8/8/7K b - - 0 1",
		"stalemated": "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1",
	}

	for name, fen := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			engine := startEngine(t)
			engine.send("position fen " + fen)

			// Act
			engine.send("go depth 2")
			lines := engine.waitFor("bestmove")

			// Assert
			assert.Equal(t, "bestmove 0000", lines[len(lines)-1])
		})
	}
}
