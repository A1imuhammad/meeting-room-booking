package models


type User struct {
	ID       string
	Email    string
	Role     string
	PassHash []byte
}
