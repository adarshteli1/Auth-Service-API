package auth

import "golang.org/x/crypto/bcrypt"

func (a *Authenticator) GeneratePassword(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return hash, err
	}

	return hash, nil
}
func (a *Authenticator) ValidatePassword(EnteredPassword string, password []byte) error {
	if err := bcrypt.CompareHashAndPassword(password, []byte(EnteredPassword)); err != nil {
		return ErrInvalidPassword
	}
	return nil
}
