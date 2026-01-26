package client

import (
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type ClientView struct {
	PoolID    string
	Name      string
	ClientID  string
	Audiences []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewClientFromDomain(c *client.Client) ClientView {
	audiences := make([]string, len(c.Audiences()))
	for i, a := range c.Audiences() {
		audiences[i] = string(a)
	}

	return ClientView{
		PoolID:    fmt.Sprintf("%d", c.PoolID()),
		Name:      string(c.Name()),
		ClientID:  string(c.ClientID()),
		Audiences: audiences,
		CreatedAt: c.CreatedAt(),
		UpdatedAt: c.UpdatedAt(),
	}
}

func NewClientSliceFromDomain(clients []*client.Client) []ClientView {
	views := make([]ClientView, len(clients))
	for i, c := range clients {
		views[i] = NewClientFromDomain(c)
	}
	return views
}
