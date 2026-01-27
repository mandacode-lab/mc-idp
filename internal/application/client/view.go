package client

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ClientView struct {
	PoolID    string
	Name      string
	ClientID  string
	Audiences []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewClientFromDomain(c *client.Client, p *pool.Pool) ClientView {
	audiences := make([]string, len(c.Audiences()))
	for i, a := range c.Audiences() {
		audiences[i] = string(a)
	}

	return ClientView{
		PoolID:    p.PoolID().String(),
		Name:      c.Name().String(),
		ClientID:  c.ClientID().String(),
		Audiences: audiences,
		CreatedAt: c.CreatedAt(),
		UpdatedAt: c.UpdatedAt(),
	}
}

func NewClientSliceFromDomain(clients []*client.Client, pools []*pool.Pool) []ClientView {
	views := make([]ClientView, len(clients))
	for i, c := range clients {
		views[i] = NewClientFromDomain(c, pools[i])
	}
	return views
}
