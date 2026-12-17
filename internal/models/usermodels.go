package models

type UserModel struct {
	Username  string   `json:"username"`
	Password  Password `json:"password"`
	Email     string   `json:"email"`
	CreatedAt string   `json:"created_at"`
}
type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Signup struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Password struct {
	Text *string
	Hash []byte
}
