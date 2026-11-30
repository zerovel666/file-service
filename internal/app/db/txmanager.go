package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type txKey struct {
	pool *pgxpool.Pool
}

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) Executor(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{pool: m.pool}).(pgx.Tx); ok {
		return tx
	}

	return m.pool
}

func (m *TxManager) WithInTx(ctx context.Context, fn func(context.Context) error) (err error) {
	key := txKey{pool: m.pool}

	if _, ok := ctx.Value(key).(pgx.Tx); ok {
		return errors.New("Вложенная транзакция не поддерживается")
	}

	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			5*time.Second,
		)
		defer cancel()

		rollbackErr := tx.Rollback(rollbackCtx)
		if rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, rollbackErr)
		}
	}()

	if err = fn(context.WithValue(ctx, key, tx)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
