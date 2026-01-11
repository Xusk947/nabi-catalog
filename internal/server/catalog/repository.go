package catalog

import (
	"context"
	db "nabi-catalog/db/gen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type IRepository interface {
	WithTx(ctx context.Context, fn func(q *db.Queries) error) error
	ReadOnly(ctx context.Context, fn func(q *db.Queries) error) error
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) IRepository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) WithTx(ctx context.Context, fn func(q *db.Queries) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	q := db.New(tx)
	err = fn(q)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return rbErr
		}
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repository) ReadOnly(ctx context.Context, fn func(q *db.Queries) error) error {
	q := db.New(r.db)
	return fn(q)
}
