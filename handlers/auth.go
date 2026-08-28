package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"taskflow-api/database"
	"taskflow-api/utils"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type registerInput struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	DateOfBirth string `json:"date_of_birth"` // expected format: YYYY-MM-DD
}

const sessionDuration = 24 * time.Hour

// secureCookies returns true when the application is running in
// production. Render serves the application over HTTPS, so cookies
// should only be sent over secure connections there.
func secureCookies() bool {
	return os.Getenv("ENV") == "production"
}

// Register handles POST /register — creates a new user account.
func Register(w http.ResponseWriter, r *http.Request) {
	var in registerInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	in.Username = strings.TrimSpace(in.Username)
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	if in.Username == "" || in.Password == "" || in.FirstName == "" || in.LastName == "" || in.Email == "" || in.DateOfBirth == "" {
		http.Error(w, "username, password, first name, last name, email, and date of birth are all required", http.StatusBadRequest)
		return
	}

	// A real email validator is a much bigger rabbit hole than it looks
	// (see: RFC 5322). This just catches obvious typos, not every
	// invalid address — the only real verification is that the address
	// works, and that requires actually emailing it.
	if !strings.Contains(in.Email, "@") || !strings.Contains(in.Email[strings.Index(in.Email, "@"):], ".") {
		http.Error(w, "that doesn't look like a valid email address", http.StatusBadRequest)
		return
	}

	dob, err := time.Parse("2006-01-02", in.DateOfBirth)
	if err != nil {
		http.Error(w, "date of birth must be in YYYY-MM-DD format", http.StatusBadRequest)
		return
	}

	if dob.After(time.Now()) {
		http.Error(w, "date of birth can't be in the future", http.StatusBadRequest)
		return
	}

	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	id, err := database.CreateUser(
		in.Username,
		hash,
		in.FirstName,
		in.LastName,
		in.Email,
		in.DateOfBirth,
	)
	if err != nil {
		// Most likely cause: the UNIQUE constraint on username or email fired.
		http.Error(w, "that username or email is already taken", http.StatusConflict)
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
		HttpOnly: true,                 // JavaScript cannot read this cookie
		Secure:   secureCookies(),      // HTTPS only in production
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
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   secureCookies(),
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
}
