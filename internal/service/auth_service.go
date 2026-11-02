package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	jwtKey []byte
}

type Claims struct {
	UserID    int    `json:"user_id"`
	CompanyID int    `json:"company_id"`
	Role      string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(secret string) *AuthService {
	return &AuthService{
		jwtKey: []byte(secret),
	}
}

func (a *AuthService) GenerateToken(userID, companyID int, role string) (string, error) {
	claims := &Claims{
		UserID:    userID,
		CompanyID: companyID,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(a.jwtKey)
}

func (a *AuthService) ParseToken(tokenString string) (int, int, string, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			return a.jwtKey, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)

	if err != nil {
		return 0, 0, "", err
	}
	if !token.Valid {
		return 0, 0, "", errors.New("invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return 0, 0, "", errors.New("invalid claims")
	}

	return claims.UserID, claims.CompanyID, claims.Role, nil
}
