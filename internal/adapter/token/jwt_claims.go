package token

import (
	"github.com/golang-jwt/jwt/v5"
)

// JWT claims types for encoding/decoding

type jwtAccessTokenClaims struct {
	PoolID   string `json:"pid"`
	ClientID string `json:"cid"`
	jwt.RegisteredClaims
}

type jwtRefreshTokenClaims struct {
	jwt.RegisteredClaims
}

type jwtIDTokenClaims struct {
	PoolID   string `json:"pid"`
	ClientID string `json:"cid"`
	jwt.RegisteredClaims
}

type jwtPendingTokenClaims struct {
	jwt.RegisteredClaims
}
