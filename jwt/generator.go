package jwt

import (
	"crypto/rsa"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// Generator signs JWTs.
type Generator interface {
	Generate(jwtContent jwt.MapClaims) (string, error)
}

type generator struct {
	privateKey *rsa.PrivateKey
}

// NewGenerator creates a Generator from the PEM-encoded RSA private key file at privatePath.
// It fails if the file cannot be read or parsed.
func NewGenerator(privatePath string) (Generator, error) {
	data, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(data)
	if err != nil {
		return nil, err
	}

	return &generator{privateKey: privateKey}, nil
}

// Generate returns a token holding the given claims, signed with the private key using RS256.
func (g *generator) Generate(jwtContent jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwtContent)
	tokenStr, err := token.SignedString(g.privateKey)
	if err != nil {
		return "", err
	}

	return tokenStr, nil
}
