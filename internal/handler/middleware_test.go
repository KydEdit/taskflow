package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type authStub struct{ err error }

func (a authStub) GenerateToken(int, int, string) (string, error) { return "token", nil }
func (a authStub) ParseToken(string) (int, int, string, error)    { return 4, 8, "admin", a.err }

func TestAuthMiddlewareAddsClaims(t *testing.T) {
	next := func(w http.ResponseWriter, r *http.Request) {
		userID, companyID, role, ok := getAuth(r)
		if !ok || userID != 4 || companyID != 8 || role != "admin" {
			t.Fatalf("unexpected auth context: %d %d %s %v", userID, companyID, role, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()
	AuthMiddleware(authStub{}, next)(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthMiddlewareRejectsInvalidToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	rec := httptest.NewRecorder()
	AuthMiddleware(authStub{err: errors.New("bad token")}, func(http.ResponseWriter, *http.Request) { t.Fatal("next called") })(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}
