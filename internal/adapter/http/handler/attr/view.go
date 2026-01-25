package attr

import (
	"time"

	appattr "github.com/mandacode-com/mandacode-idp/internal/application/attr"
)

type AttributeView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	DataType  string    `json:"data_type"`
	System    bool      `json:"system"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewAttributeFromApplication(a appattr.AttributeView) AttributeView {
	return AttributeView{
		ID:        a.ID,
		Name:      a.Name,
		DataType:  a.DataType,
		System:    a.System,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}
