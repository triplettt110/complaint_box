package controller

import (
	"myapp/utils/httpResp"
	"net/http"
)

// AuthMiddleware blocks requests with no valid session cookie
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			httpResp.RespondWithError(w, http.StatusUnauthorized, "Unauthorized: please login first")
			return
		}
		next(w, r)
	}
}

// StaffOnly allows only users with role=staff
func StaffOnly(next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Cookie("session_role")
		if role == nil || role.Value != "staff" {
			httpResp.RespondWithError(w, http.StatusForbidden, "Forbidden: staff access only")
			return
		}
		next(w, r)
	})
}
