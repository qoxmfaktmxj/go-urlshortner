package service

import (
	"bytes"
	"testing"
)

func TestShortCodeGeneratorGenerate(t *testing.T) {
	t.Parallel()

	generator := ShortCodeGenerator{
		Reader:   bytes.NewReader([]byte{0, 1, 2, 3, 4, 5, 6}),
		Alphabet: "abcdefg",
	}

	code, err := generator.Generate(7)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if code != "abcdefg" {
		t.Fatalf("Generate() = %q, want %q", code, "abcdefg")
	}
}

func TestShortCodeGeneratorRejectsTooShortLength(t *testing.T) {
	t.Parallel()

	_, err := NewShortCodeGenerator().Generate(3)
	if err == nil {
		t.Fatal("expected error for short length")
	}
}
