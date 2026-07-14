// Package interfaces holds the ports of the Warehouse BC. It depends on
// entities only; no implementation, no DB driver, no web framework live here.
package interfaces

import (
	"errors"

	"warehouse.local/core/entities"
)

// ErrArticleNotFound is returned by FindByID/Delete when no article matches.
var ErrArticleNotFound = errors.New("article not found")

// ArticleRepository is the ONLY persistence port of the Warehouse BC.
//
// It exposes aggregate-level operations only. There is deliberately no
// InventoryRepository: InventoryLevel is an entity inside the Article
// aggregate and is loaded/saved exclusively through its root — a separate
// port would break the aggregate boundary.
//
// Save is idempotent for the same aggregate state (repeating it leaves the
// store unchanged). The concrete MySQL implementation and the dual-write
// decorator arrive in a later lesson (CP4); this package stays free of them.
type ArticleRepository interface {
	Save(article *entities.Article) error
	FindByID(id string) (*entities.Article, error)
	List() ([]*entities.Article, error)
	Delete(id string) error
}
