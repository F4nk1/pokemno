package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

const (
	AccessTokenDuration  = 15 * time.Minute
	RefreshTokenDuration = 7 * 24 * time.Hour
	TokenType            = "Bearer"
	Issuer               = "pokemno-api"

	TokenUseAccess  = "access"
	TokenUseRefresh = "refresh"
)

type Auth struct {
	accessSecret  []byte
	refreshSecret []byte
}

func NewAuth(accessSecret, refreshSecret string) *Auth {
	return &Auth{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
	}
}

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// HashToken hashes refresh tokens with SHA-256 before storing/looking up in the sessions table
// so a leaked database dump cannot be used to impersonate active players.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (a *Auth) GenerateAuthToken(userId, username, role string) (*model.Token, time.Time, error) {
	now := time.Now().UTC()
	accessExpiry := now.Add(AccessTokenDuration)
	refreshExpiry := now.Add(RefreshTokenDuration)

	accessToken, err := a.generateToken(userId, username, role, TokenUseAccess, accessExpiry, a.accessSecret)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := a.generateToken(userId, username, role, TokenUseRefresh, refreshExpiry, a.refreshSecret)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &model.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(AccessTokenDuration.Seconds()),
		TokenType:    TokenType,
	}, refreshExpiry, nil
}

func (a *Auth) generateToken(userId, username, role, tokenUse string, expiry time.Time, secret []byte) (string, error) {
	now := time.Now().UTC()
	claims := model.Claims{
		UserId:   userId,
		Username: username,
		Role:     role,
		TokenUse: tokenUse,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   userId,
			ExpiresAt: jwt.NewNumericDate(expiry),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func (a *Auth) ValidateAccessToken(tokenString string) (*model.Claims, error) {
	return a.validateToken(tokenString, TokenUseAccess, a.accessSecret)
}

func (a *Auth) ValidateRefreshToken(tokenString string) (*model.Claims, error) {
	return a.validateToken(tokenString, TokenUseRefresh, a.refreshSecret)
}

func (a *Auth) validateToken(tokenString, expectedUse string, secret []byte) (*model.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &model.Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if claims, ok := token.Claims.(*model.Claims); ok && token.Valid && claims.TokenUse == expectedUse && claims.UserId != "" {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
