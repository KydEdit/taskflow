package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthTokenRoundTrip(t *testing.T) {
	svc := NewAuthService("a-long-test-secret")
	token, err := svc.GenerateToken(42, 7, "manager")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	userID, companyID, role, err := svc.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if userID != 42 || companyID != 7 || role != "manager" {
		t.Fatalf("unexpected claims: user=%d company=%d role=%s", userID, companyID, role)
	}
}

func TestAuthRejectsExpiredAndWrongAlgorithm(t *testing.T) {
	svc := NewAuthService("a-long-test-secret")
	claims := &Claims{UserID: 1, CompanyID: 1, Role: "admin", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("a-long-test-secret"))
	if _, _, _, err := svc.ParseToken(signed); err == nil {
		t.Fatal("expected expired token to be rejected")
	}

	none := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	unsigned, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, _, _, err := svc.ParseToken(unsigned); err == nil {
		t.Fatal("expected alg=none token to be rejected")
	}
}
