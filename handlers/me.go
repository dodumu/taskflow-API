package handlers

import (
	"encoding/json"
	"net/http"

	"taskflow-api/middleware"
)

// Me handles GET /me — lets the frontend ask "is there a logged-in
// user for this cookie?" on page load, without needing a dedicated
// session-check endpoint of its own. It sits behind RequireAuth, so if
// this handler runs at all, the user is already known good.
func Me(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)
	json.NewEncoder(w).Encode(map[string]any{
		"id":       user.ID,
		"username": user.Username,
	})
}
