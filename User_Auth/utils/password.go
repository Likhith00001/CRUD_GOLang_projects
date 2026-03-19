package utils

import "golang.org/x/crypto/bcrypt"

func PasswordHashing(password string) (string, error) {

	hashpassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(hashpassword), err

}

func HashToPassword(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	return err == nil
}
