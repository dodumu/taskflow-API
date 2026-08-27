package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"taskflow-api/database"
	"taskflow-api/utils"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

const sessionDuration = 24 * time.Hour

// Register handles POST /register — creates a new user account.
func Register(w http.ResponseWriter, r *http.Request) {
	var creds credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if creds.Username == "" || creds.Password == "" {
		http.Error(w, "username and password are required", http.StatusBadRequest)
		return
	}

	hash, err := utils.HashPassword(creds.Password)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	id, err := database.CreateUser(creds.Username, hash)
	if err != nil {
		// Most likely cause: the UNIQUE constraint on username fired.
		http.Error(w, "username already taken", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}

// Login handles POST /login — verifies credentials and, on success,
// creates a session and sets it as an HTTP-only cookie.
func Login(w http.ResponseWriter, r *http.Request) {
	var creds credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByUsername(creds.Username)
	if err != nil {
		// Same message whether the username doesn't exist or the
		// password is wrong — don't let this endpoint be used to
		// discover which usernames are registered.
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	if !utils.CheckPassword(user.PasswordHash, creds.Password) {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	sessionID, err := utils.NewSessionID()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(sessionDuration)
	if err := database.CreateSession(sessionID, user.ID, expiresAt); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Expires:  expiresAt,
		HttpOnly: true,                 // JavaScript on the page can't read this cookie
		SameSite: http.SameSiteLaxMode, // basic CSRF mitigation
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
}

// Logout handles POST /logout — deletes the session server-side and
// tells the browser to drop the cookie.
func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = database.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Expires:  time.Unix(0, 0), // in the past → browser deletes it immediately
		HttpOnly: true,
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
}

// Me handles GET /me — lets the frontend ask "who am I, if anyone?" on
// page load, so a refresh doesn't force the user back to the login
// screen while their session cookie is still valid.
