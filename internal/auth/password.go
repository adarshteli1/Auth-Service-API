package auth

import "golang.org/x/crypto/bcrypt"

type Password struct {
	Text *string
	Hash []byte
}

func (p *Password) Set(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.Text = &password
	p.Hash = hash
	return nil
}
func (p *Password) ValidatePassword(EnteredPassword string, password Password) error {
	return bcrypt.CompareHashAndPassword(password.Hash, []byte(EnteredPassword))
}
