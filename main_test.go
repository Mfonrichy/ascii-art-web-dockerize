package main

import (
	"strings"
	"testing"
)


func TestPrintAscii_WithValidInput(t *testing.T) {
	input := "A"
	banner := "standard"

	result, err := printAscii(input, banner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == "" {
		t.Fatal("expected ASCII output, got empty string")
	}

	
	if !strings.Contains(result, "\n") {
		t.Error("expected multi-line ASCII output")
	}
}



func TestPrintAscii_NewlineHandling(t *testing.T) {
	input := "A\\nA"
	banner := "standard"

	result, err := printAscii(input, banner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should produce output for multiple lines
	lines := strings.Count(result, "\n")
	if lines < 2 {
		t.Error("expected multiple lines from newline input")
	}
}



func TestPrintAscii_InvalidBanner(t *testing.T) {
	input := "A"
	banner := "invalid_banner"

	_, err := printAscii(input, banner)
	if err == nil {
		t.Error("expected error for invalid banner, got nil")
	}
}