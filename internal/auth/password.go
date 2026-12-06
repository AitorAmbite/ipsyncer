package auth

import (
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const passwordCost = 12

// A fixed cost-12 bcrypt value keeps the unknown-user path comparable.
const missingUserHash = "$2a$12$4rhD9KgIY/uvwP8Tbb8mtueJ2X.PEZr1Y5VixsLjEX.w9bDUH0FfW"

func ValidCredentials(username, password string) bool {
	return strings.TrimSpace(username) != "" && utf8.RuneCountInString(username) <= 128 &&
		validPassword(password)
}

func validPassword(password string) bool {
	return len(password) >= 1 && len(password) <= 72
}

func HashPassword(password string) (string, error) {
	if !validPassword(password) {
		return "", errors.New("IPSYNCER_ADMIN_PASSWORD debe tener entre 1 y 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	return string(hash), err
}

func VerifyPassword(hash, password string) bool {
	if !validPassword(password) {
		return false
	}
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword([]byte(missingUserHash), []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
