// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnginePrintsNothingBeforeFirstAnswer(t *testing.T) {
	// Arrange
	engine := startEngine(t)

	// Act
	engine.send("uci")
	lines := engine.waitFor("uciok")

	// Assert
	assert.Contains(t, lines[0], "id name")
}
