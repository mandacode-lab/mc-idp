package persistence

import (
	"github.com/mandacode-com/mandacode-idp/ent"
)

// Client wraps the ent client for persistence operations.
type Client struct {
	Ent *ent.Client
}

// NewClient creates a new persistence client.
func NewClient(entClient *ent.Client) *Client {
	return &Client{Ent: entClient}
}
