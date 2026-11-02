package handler

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const (
	userIDContextKey    = contextKey("userID")
	companyIDContextKey = contextKey("companyID")
	roleContextKey      = contextKey("role")
)

func AuthMiddleware(
	auth AuthService,
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeError(w, http.StatusUnauthorized, "invalid authorization header")
			return
		}

		userID, companyID, role, err := auth.ParseToken(parts[1])
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		ctx := context.WithValue(
			r.Context(),
			userIDContextKey,
			userID,
		)
		ctx = context.WithValue(
			ctx,
			companyIDContextKey,
			companyID,
		)
		ctx = context.WithValue(
			ctx,
			roleContextKey,
			role,
		)

		next(
			w,
			r.WithContext(ctx),
		)
	}
}
