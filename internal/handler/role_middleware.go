package handler

import "net/http"

func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actualRole, ok := r.Context().Value(roleContextKey).(string)
		if !ok || actualRole != role {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		next(w, r)
	}
}
