package jwtmanager

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the JWT claims structure
type Claims struct {
	UserID    string                 `json:"sub"`
	ExpiresAt *jwt.NumericDate       `json:"exp"`
	IssuedAt  *jwt.NumericDate       `json:"iat"`
	Custom    map[string]interface{} `json:"-"`
}

// JWTManager handles JWT token generation and validation
type JWTManager struct {
	secret     []byte
	expiration time.Duration
}

// NewJWTManager creates a new JWTManager instance
func NewJWTManager(secret string, expiration time.Duration) *JWTManager {
	return &JWTManager{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// GenerateToken generates a JWT token for the given user ID and custom claims
func (jm *JWTManager) GenerateToken(userID string, customClaims map[string]interface{}) (string, error) {
	now := time.Now()
	expiresAt := now.Add(jm.expiration)

	// Create standard claims
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": jwt.NewNumericDate(now),
		"exp": jwt.NewNumericDate(expiresAt),
	}

	// Add custom claims
	for key, value := range customClaims {
		claims[key] = value
	}

	// Create token with HMAC-SHA256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token with secret
	tokenString, err := token.SignedString(jm.secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims
func (jm *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	// Parse token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jm.secret, nil
	})

	if err != nil {
		return nil, err
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Extract user ID
	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("missing or invalid user ID in token")
	}

	// Extract expiration
	var exp *jwt.NumericDate
	if expVal, ok := claims["exp"].(*jwt.NumericDate); ok {
		exp = expVal
	} else if expFloat, ok := claims["exp"].(float64); ok {
		exp = jwt.NewNumericDate(time.Unix(int64(expFloat), 0))
	}

	// Extract issued at
	var iat *jwt.NumericDate
	if iatVal, ok := claims["iat"].(*jwt.NumericDate); ok {
		iat = iatVal
	} else if iatFloat, ok := claims["iat"].(float64); ok {
		iat = jwt.NewNumericDate(time.Unix(int64(iatFloat), 0))
	}

	// Extract custom claims (everything except standard claims)
	customClaims := make(map[string]interface{})
	standardClaims := map[string]bool{
		"sub": true,
		"exp": true,
		"iat": true,
		"nbf": true,
		"jti": true,
	}
	for key, value := range claims {
		if !standardClaims[key] {
			customClaims[key] = value
		}
	}

	return &Claims{
		UserID:    userID,
		ExpiresAt: exp,
		IssuedAt:  iat,
		Custom:    customClaims,
	}, nil
}

