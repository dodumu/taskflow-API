package middleware

import (
	"context"
	"net/http"
	"time"

	"taskflow-api/database"
	"taskflow-api/models"
)

// contextKey is an unexported type so our context key can never
// collide with a key set by another package (a plain string key
// could).
type contextKey string

const userContextKey contextKey = "user"

// RequireAuth wraps a handler so it only runs for requests carrying a
// valid, unexpired session cookie. On success, it attaches the
// logged-in user to the request context so the wrapped handler can
// read it back with UserFromContext.
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		session, err := database.GetSession(cookie.Value)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if time.Now().After(session.ExpiresAt) {
			_ = database.DeleteSession(session.ID)
			http.Error(w, "session expired", http.StatusUnauthorized)
			return
		}

		user, err := database.GetUserByID(session.UserID)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next(w, r.WithContext(ctx))
	}
}

// UserFromContext retrieves the user attached by RequireAuth. It's
// only meaningful inside a handler that RequireAuth wraps.
func UserFromContext(r *http.Request) (*models.User, bool) {
	user, ok := r.Context().Value(userContextKey).(*models.User)
	return user, ok
}
