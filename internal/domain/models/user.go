package models

import "time"

type User struct {
	ID        string
	Email     string
	Role      string
	PassHash  []byte
	CreatedAt time.Time
}
