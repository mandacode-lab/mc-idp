package client

import (
	"time"

	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
)

type ClientView struct {
	PoolID    string    `json:"pool_id"`
	Name      string    `json:"name"`
	ClientID  string    `json:"client_id"`
	Audiences []string  `json:"audiences"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewClientFromApplication(c appclient.ClientView) ClientView {
	return ClientView{
		PoolID:    c.PoolID,
		Name:      c.Name,
		ClientID:  c.ClientID,
		Audiences: c.Audiences,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}
