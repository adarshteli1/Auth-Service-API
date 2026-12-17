package auth

import "golang.org/x/crypto/bcrypt"

func Set(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return hash, err
	}

	return hash, nil
}
func ValidatePassword(EnteredPassword string, password []byte) error {
	return bcrypt.CompareHashAndPassword(password, []byte(EnteredPassword))
}
