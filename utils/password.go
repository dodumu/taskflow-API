package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword turns a plaintext password into a bcrypt hash suitable
// for storing in the database. bcrypt bakes in a random salt and a
// deliberately slow cost factor, so never store or compare plaintext
// passwords directly.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword reports whether the plaintext password matches the
// stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
