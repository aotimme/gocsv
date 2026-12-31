package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestReadAllEmptyInputReturnsEOF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.csv")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	inputCsv, err := NewInputCsv(path)
	if err != nil {
		t.Fatal(err)
	}
	defer inputCsv.Close()
	rows, err := inputCsv.ReadAll()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF for empty input, got %v (rows=%v)", err, rows)
	}
	if len(rows) != 0 {
		t.Fatalf("expected no rows, got %v", rows)
	}
}

func TestEmptyInputCommandsReportErrorWithoutPanic(t *testing.T) {
	testCases := [][]string{
		{"describe"},
		{"head", "-n", "+1"},
		{"tail", "-n", "1"},
		{"clean"},
	}
	for _, args := range testCases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			for _, debug := range []bool{false, true} {
				command := commandForTest(t, append(args, "--debug="+strconv.FormatBool(debug))...)
				command.Stdin = strings.NewReader("")
				var stdout, stderr bytes.Buffer
				command.Stdout, command.Stderr = &stdout, &stderr
				err := command.Run()
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("expected command failure, got %v; stderr: %s", err, &stderr)
				}
				if !debug && exitErr.ExitCode() != 1 {
					t.Fatalf("expected exit code 1, got %d; stderr: %s", exitErr.ExitCode(), &stderr)
				}
				if !debug && strings.Contains(stderr.String(), "panic:") {
					t.Fatalf("unexpected panic: %s", &stderr)
				}
				if !strings.Contains(stderr.String(), "EOF") {
					t.Fatalf("expected EOF error message, got: %s", &stderr)
				}
			}
		})
	}
}
