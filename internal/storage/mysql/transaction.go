package mysql

import (
	"context"
	"fmt"
	"taskmanager/internal/repository"

	"gorm.io/gorm"
)

type txKey struct{}

type TransactionManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

var _ repository.TransactionManager = (*TransactionManager)(nil)

func (m *TransactionManager) WithinTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	if _, ok := transactionFromContext(ctx); ok {
		return fn(ctx)
	}

	err := m.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			txCtx := context.WithValue(ctx, txKey{}, tx)

			if err := fn(txCtx); err != nil {
				return err
			}

			return nil
		})

	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

func transactionFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)

	return tx, ok
}

func dbWithContext(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := transactionFromContext(ctx); ok {
		return tx.WithContext(ctx)
	}

	return db.WithContext(ctx)
}
