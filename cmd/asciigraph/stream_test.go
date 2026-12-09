package main

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
)

func TestRealtimeReportsInputError(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "-r")
	cmd.Stdin = strings.NewReader("1\n" + strings.Repeat("0", bufio.MaxScanTokenSize) + "\n")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected a nonzero exit after the input error, got %q", output)
	}
	if !strings.Contains(string(output), "token too long") {
		t.Fatalf("expected the scanner's error, got %q (%v)", output, err)
	}
}
