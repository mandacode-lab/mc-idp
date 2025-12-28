package namespace

import "time"

func (n *Namespace) UpdateName(name NamespaceName) {
	n.name = name
	n.updatedAt = time.Now()
}
