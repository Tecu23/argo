// Copyright (C) 2025 Tecu23
// Licensed under GNU GPL v3

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// enginePath is the engine binary that TestMain builds once for all tests.
var enginePath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "argo-uci-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, "create temp dir:", err)
		os.Exit(1)
	}

	enginePath = filepath.Join(dir, "argo")
	out, err := exec.Command("go", "build", "-tags", "embed", "-o", enginePath, ".").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build engine: %v\n%s", err, out)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// uciEngine is a running engine process that a test talks to the way a chess
// GUI does: commands in on stdin, answers out on stdout.
type uciEngine struct {
	t     *testing.T
	stdin io.WriteCloser
	lines chan string
}

func startEngine(t *testing.T) *uciEngine {
	t.Helper()

	cmd := exec.Command(enginePath)
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())

	engine := &uciEngine{t: t, stdin: stdin, lines: make(chan string, 4096)}
	go func() {
		defer close(engine.lines)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			engine.lines <- scanner.Text()
		}
	}()

	t.Cleanup(func() {
		stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	return engine
}

func (e *uciEngine) send(command string) {
	e.t.Helper()

	_, err := fmt.Fprintln(e.stdin, command)
	require.NoError(e.t, err)
}

// waitFor reads the engine's output up to and including the first line that
// starts with prefix, and returns those lines. It fails the test if the engine
// exits or stays silent for five seconds first.
func (e *uciEngine) waitFor(prefix string) []string {
	e.t.Helper()

	var seen []string
	timeout := time.After(5 * time.Second)
	for {
		select {
		case line, ok := <-e.lines:
			if !ok {
				require.FailNowf(e.t, "engine exited", "while waiting for %q, after printing %q", prefix, seen)
			}
			seen = append(seen, line)
			if strings.HasPrefix(line, prefix) {
				return seen
			}
		case <-timeout:
			require.FailNowf(e.t, "engine did not answer", "no %q within 5s, after printing %q", prefix, seen)
		}
	}
}
