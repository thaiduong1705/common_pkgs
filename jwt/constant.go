package jwt

import "time"

// AccessTokenExpiration is how long an access token stays valid after it is issued.
const AccessTokenExpiration = time.Hour * 1

// UserIDKey is the gin context key under which Auth stores the authenticated user ID.
const UserIDKey = "userId"
