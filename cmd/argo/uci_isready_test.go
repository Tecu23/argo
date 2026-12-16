// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package main

import "testing"

func TestEngineAnswersIsReadyWhileSearching(t *testing.T) {
	// Arrange
	engine := startEngine(t)
	engine.send("go infinite")
	engine.waitFor("info depth 2")

	// Act
	engine.send("isready")

	// Assert
	engine.waitFor("readyok")
	engine.send("stop")
	engine.waitFor("bestmove")
}
