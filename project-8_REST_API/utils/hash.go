package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(rawPassword string) (string, error) {

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(rawPassword), 14)

	return string(hashedBytes), err
}

func ComparePassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

	return err == nil
}
