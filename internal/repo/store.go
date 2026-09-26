// Package repo is a thin data-access layer over the sqlc-generated queries,
// adding transaction support. Nothing outside this package imports internal/db/gen directly.
package repo

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

type Store struct {
	*gen.Queries
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Queries: gen.New(db),
		db:      db,
	}
}

// ExecTx runs fn inside a database transaction, committing on success and
// rolling back if fn returns an error or panics.
func (s *Store) ExecTx(ctx context.Context, fn func(q *gen.Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	q := s.Queries.WithTx(tx)
	if err := fn(q); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx error: %w, rollback error: %v", err, rbErr)
		}
		return err
	}

	return tx.Commit()
}
