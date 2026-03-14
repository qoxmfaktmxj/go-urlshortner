package service

import (
	"crypto/rand"
	"fmt"
	"io"
)

const (
	DefaultCodeLength = 7
	defaultAlphabet   = "abcdefghijklmnopqrstuvwxyz0123456789"
)

type ShortCodeGenerator struct {
	Reader   io.Reader
	Alphabet string
}

func NewShortCodeGenerator() ShortCodeGenerator {
	return ShortCodeGenerator{
		Reader:   rand.Reader,
		Alphabet: defaultAlphabet,
	}
}

func (g ShortCodeGenerator) Generate(length int) (string, error) {
	if length < 4 {
		return "", fmt.Errorf("short code length must be at least 4")
	}

	alphabet := g.Alphabet
	if alphabet == "" {
		alphabet = defaultAlphabet
	}

	reader := g.Reader
	if reader == nil {
		reader = rand.Reader
	}

	raw := make([]byte, length)
	if _, err := io.ReadFull(reader, raw); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	buf := make([]byte, length)
	for i, b := range raw {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}

	return string(buf), nil
}
