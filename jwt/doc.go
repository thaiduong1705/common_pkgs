// Package jwt signs and validates RS256 JSON Web Tokens.
//
// Signing and validation are separate so a service only needs the key it uses:
// the service that issues tokens builds a Generator from the private key, and
// services that only check tokens build a Validator from the public key.
package jwt
