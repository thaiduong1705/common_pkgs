package jwt

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestNewGenerator(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		setupPath   func(t *testing.T) string
		expectedErr bool
	}{
		{
			name:      "success",
			setupPath: func(t *testing.T) string { return newTestKeys(t).privatePath },
		},
		{
			name:        "private key file not found",
			setupPath:   func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing.pem") },
			expectedErr: true,
		},
		{
			name:        "private key is not valid pem",
			setupPath:   func(t *testing.T) string { return writeFile(t, "not a pem") },
			expectedErr: true,
		},
		{
			name:        "public key given instead of private key",
			setupPath:   func(t *testing.T) string { return newTestKeys(t).publicPath },
			expectedErr: true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gen, err := NewGenerator(tc.setupPath(t))
			if tc.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, gen)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, gen)
		})
	}
}

func TestGenerator_Generate(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		claims      jwt.MapClaims
		expectedErr string
	}{
		{name: "success", claims: jwt.MapClaims{"sub": "1"}},
		{name: "empty claims", claims: jwt.MapClaims{}},
		{name: "unmarshalable claims", claims: jwt.MapClaims{"x": make(chan int)}, expectedErr: "json: unsupported type: chan int"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			keys := newTestKeys(t)
			gen, err := NewGenerator(keys.privatePath)
			assert.NoError(t, err)

			token, err := gen.Generate(tc.claims)
			if tc.expectedErr != "" {
				assert.EqualError(t, err, tc.expectedErr)
				assert.Empty(t, token)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, strings.Split(token, "."), 3)

			// The token must be RS256-signed with the matching key and carry the claims.
			parsed, err := jwt.Parse(token, func(*jwt.Token) (any, error) {
				return &keys.key.PublicKey, nil
			}, jwt.WithValidMethods([]string{"RS256"}))
			assert.NoError(t, err)
			assert.True(t, parsed.Valid)
			assert.Equal(t, tc.claims, parsed.Claims.(jwt.MapClaims))
		})
	}
}

func TestGenerator_Generate_SignatureBoundToKey(t *testing.T) {
	t.Parallel()
	signer := newTestKeys(t)
	other := newTestKeys(t)

	gen, err := NewGenerator(signer.privatePath)
	assert.NoError(t, err)
	token, err := gen.Generate(jwt.MapClaims{"sub": "1"})
	assert.NoError(t, err)

	_, err = jwt.Parse(token, func(*jwt.Token) (any, error) {
		return &other.key.PublicKey, nil
	})
	assert.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
}
