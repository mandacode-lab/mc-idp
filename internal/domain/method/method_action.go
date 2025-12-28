package method

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/namespace"
)

func (m *Method) UpdatePath(path MethodPath) {
	m.updatedAt = time.Now()
	m.path = path
}

func (m *Method) UpdateName(name MethodName) {
	m.updatedAt = time.Now()
	m.name = name
}

func (m *Method) UpdateNamespace(namespaceID namespace.NamespaceID) {
	m.updatedAt = time.Now()
	m.namespace = namespaceID
}

func (m *Method) UpdateOAuth(oauth *OAuthMethod) {
	m.updatedAt = time.Now()
	m.oauth = oauth
}
