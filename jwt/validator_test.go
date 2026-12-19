package jwt

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestNewValidator(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name        string
		setupPath   func(t *testing.T) string
		expectedErr bool
	}{
		{
			name:      "success",
			setupPath: func(t *testing.T) string { return newTestKeys(t).publicPath },
		},
		{
			name:        "public key file not found",
			setupPath:   func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing.pem") },
			expectedErr: true,
		},
		{
			name:        "public key is not valid pem",
			setupPath:   func(t *testing.T) string { return writeFile(t, "not a pem") },
			expectedErr: true,
		},
		{
			name:        "private key given instead of public key",
			setupPath:   func(t *testing.T) string { return newTestKeys(t).privatePath },
			expectedErr: true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			val, err := NewValidator(tc.setupPath(t))
			if tc.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, val)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, val)
		})
	}
}

func TestValidator_Validate(t *testing.T) {
	t.Parallel()

	// sign creates a token with the lib directly so Validator is tested independently of Generator.
	sign := func(t *testing.T, keys testKeys, claims jwt.MapClaims) string {
		t.Helper()
		token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(keys.key)
		assert.NoError(t, err)
		return token
	}

	testcases := []struct {
		name           string
		setup          func(t *testing.T, keys testKeys) string
		expectedClaims jwt.MapClaims
		expectedErr    error
	}{
		{
			name: "success",
			setup: func(t *testing.T, keys testKeys) string {
				return sign(t, keys, jwt.MapClaims{"sub": "1"})
			},
			expectedClaims: jwt.MapClaims{"sub": "1"},
		},
		{
			name: "expired token",
			setup: func(t *testing.T, keys testKeys) string {
				return sign(t, keys, jwt.MapClaims{"sub": "1", "exp": 100})
			},
			expectedErr: jwt.ErrTokenExpired,
		},
		{
			name: "not valid yet",
			setup: func(t *testing.T, keys testKeys) string {
				return sign(t, keys, jwt.MapClaims{"sub": "1", "nbf": 99999999999})
			},
			expectedErr: jwt.ErrTokenNotValidYet,
		},
		{
			name:        "empty string",
			setup:       func(t *testing.T, keys testKeys) string { return "" },
			expectedErr: jwt.ErrTokenMalformed,
		},
		{
			name:        "trash string",
			setup:       func(t *testing.T, keys testKeys) string { return "abc" },
			expectedErr: jwt.ErrTokenMalformed,
		},
		{
			name: "signed by a different key",
			setup: func(t *testing.T, keys testKeys) string {
				return sign(t, newTestKeys(t), jwt.MapClaims{"sub": "1"})
			},
			expectedErr: jwt.ErrTokenSignatureInvalid,
		},
		{
			name: "tampered payload",
			setup: func(t *testing.T, keys testKeys) string {
				parts := strings.Split(sign(t, keys, jwt.MapClaims{"sub": "1"}), ".")
				parts[1] = base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"2"}`))
				return strings.Join(parts, ".")
			},
			expectedErr: jwt.ErrTokenSignatureInvalid,
		},
		{
			name: "wrong algo HS256",
			setup: func(t *testing.T, keys testKeys) string {
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1"}).
					SignedString([]byte("secret"))
				assert.NoError(t, err)
				return token
			},
			expectedErr: jwt.ErrTokenSignatureInvalid,
		},
		{
			name: "alg none",
			setup: func(t *testing.T, keys testKeys) string {
				token, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"sub": "1"}).
					SignedString(jwt.UnsafeAllowNoneSignatureType)
				assert.NoError(t, err)
				return token
			},
			expectedErr: jwt.ErrTokenSignatureInvalid,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			keys := newTestKeys(t)
			val, err := NewValidator(keys.publicPath)
			assert.NoError(t, err)

			claims, err := val.Validate(tc.setup(t, keys))
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, claims)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedClaims, claims)
		})
	}
}

// TestGeneratorValidator_RoundTrip checks that both halves work together from the same key pair.
func TestGeneratorValidator_RoundTrip(t *testing.T) {
	t.Parallel()
	keys := newTestKeys(t)

	gen, err := NewGenerator(keys.privatePath)
	assert.NoError(t, err)
	val, err := NewValidator(keys.publicPath)
	assert.NoError(t, err)

	token, err := gen.Generate(jwt.MapClaims{"sub": "user-1", "role": "admin"})
	assert.NoError(t, err)

	claims, err := val.Validate(token)
	assert.NoError(t, err)
	assert.Equal(t, jwt.MapClaims{"sub": "user-1", "role": "admin"}, claims)
}
