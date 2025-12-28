package method

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/namespace"
)

type Method struct {
	id         MethodID
	path       MethodPath
	name       MethodName
	methodType MethodType
	createdAt  time.Time
	updatedAt  time.Time

	// Edges
	namespace namespace.NamespaceID
	oauth     *OAuthMethod
}

func NewMethod(
	id MethodID,
	path MethodPath,
	name MethodName,
	methodType MethodType,
	createdAt time.Time,
	updatedAt time.Time,
	namespace namespace.NamespaceID,
	oauth *OAuthMethod,
) *Method {
	return &Method{
		id:         id,
		path:       path,
		name:       name,
		methodType: methodType,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
		namespace:  namespace,
		oauth:      oauth,
	}
}

func (m *Method) ID() MethodID                     { return m.id }
func (m *Method) Path() MethodPath                 { return m.path }
func (m *Method) Name() MethodName                 { return m.name }
func (m *Method) MethodType() MethodType           { return m.methodType }
func (m *Method) CreatedAt() time.Time             { return m.createdAt }
func (m *Method) UpdatedAt() time.Time             { return m.updatedAt }
func (m *Method) Namespace() namespace.NamespaceID { return m.namespace }
func (m *Method) OAuth() *OAuthMethod              { return m.oauth }
