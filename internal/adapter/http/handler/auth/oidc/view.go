package oidc

import (
	"time"
)

type UserView struct {
	Subject   string    `json:"subject"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
