// Package security owns authentication cryptography adapters.
package security

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
)

// RandomSource creates cryptographically strong tokens and numeric codes.
type RandomSource struct{}

// NewRandomSource creates a random source.
func NewRandomSource() RandomSource {
	return RandomSource{}
}

// Token returns a URL-safe random token.
func (RandomSource) Token(bytes int) (string, error) {
	if bytes <= 0 {
		return "", fmt.Errorf("token bytes must be positive")
	}
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Digits returns a numeric verification code.
func (RandomSource) Digits(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("digit length must be positive")
	}
	out := make([]byte, length)
	for i := range out {
		value, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		out[i] = byte('0' + value.Int64())
	}
	return string(out), nil
}
