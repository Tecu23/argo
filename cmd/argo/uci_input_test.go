// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package main

import "testing"

func TestEngineSurvivesMalformedPositionCommand(t *testing.T) {
	tests := map[string]string{
		"no arguments":                   "position",
		"fen without a position":         "position fen",
		"truncated fen":                  "position fen rnbqkbnr/pppp",
		"move shorter than four letters": "position startpos moves e2",
		"promotion without a piece":      "position fen 8/4P3/8/8/8/8/8/K6k w - - 0 1 moves e7e8",
	}

	for name, command := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			engine := startEngine(t)

			// Act
			engine.send(command)
			engine.send("isready")

			// Assert
			engine.waitFor("readyok")
		})
	}
}

func TestEngineSearchesWhenGoLimitHasNoValue(t *testing.T) {
	// Arrange
	engine := startEngine(t)

	// Act
	engine.send("go depth")
	engine.waitFor("info depth 2")
	engine.send("stop")

	// Assert
	engine.waitFor("bestmove")
}
