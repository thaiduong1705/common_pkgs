package jwt

import (
	"crypto/rsa"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// Validator verifies JWTs.
type Validator interface {
	Validate(tokenStr string) (jwt.MapClaims, error)
}

type validator struct {
	publicKey *rsa.PublicKey
}

// NewValidator creates a Validator from the PEM-encoded RSA public key file at publicPath.
// It fails if the file cannot be read or parsed.
func NewValidator(publicPath string) (Validator, error) {
	data, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, err
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(data)
	if err != nil {
		return nil, err
	}

	return &validator{publicKey: publicKey}, nil
}

// Validate verifies the token's RS256 signature with the public key, checks its time-based
// claims when present, and returns the claims.
func (v *validator) Validate(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodRS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return v.publicKey, nil
	},
		jwt.WithValidMethods([]string{"RS256"}),
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !token.Valid || !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
