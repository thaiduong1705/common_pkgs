package utils

import (
	"crypto/rand"
	"math/big"
)

// StringGenerator generates random strings.
type StringGenerator interface {
	// Generate returns a random alphanumeric string of the given length.
	Generate(length int) (string, error)
	// EncodeBase62 converts n to its base62 representation using the alphabet 0-9a-zA-Z.
	EncodeBase62(n uint64) string
}

type stringGenerator struct{}

// NewStringGenerator creates a StringGenerator that uses a cryptographically secure random source.
func NewStringGenerator() StringGenerator {
	return &stringGenerator{}
}

// Generate returns a cryptographically random alphanumeric string.
func (g *stringGenerator) Generate(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)

	for i := range result {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		result[i] = charset[num.Int64()]
	}

	return string(result), nil
}

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// EncodeBase62 converts n to its base62 representation using the alphabet 0-9a-zA-Z.
func (g *stringGenerator) EncodeBase62(n uint64) string {
	if n == 0 {
		return string(base62Alphabet[0])
	}

	var encoded []byte
	for n > 0 {
		remainder := n % 62
		encoded = append(encoded, base62Alphabet[remainder])
		n /= 62
	}

	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded)
}
