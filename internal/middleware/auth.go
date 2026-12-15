package middleware

import (
	"net/http"
)

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := SessionStore.Get(r, "auth-session")
		if err != nil {
			http.Error(w, `{"error": "Неавторизованный доступ"}`, http.StatusUnauthorized)
			return
		}

		userID, ok := session.Values["user_id"]
		if !ok || userID == nil {
			http.Error(w, `{"error": "Неавторизованный доступ"}`, http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
