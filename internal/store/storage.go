package store

import (
	"api/internal/utils"
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	QueryTimeoutTransaction = time.Second * 5
)
var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Second * 5
)

type Storage struct {
	Users interface {
		Create(context.Context, *sql.Tx, *User) error
		CreateAndInvite(ctx context.Context, user *User, token string, expTime time.Duration) error
		GetByEmail(ctx context.Context, email string) (*User, error)
		GetById(ctx context.Context, id string) (*User, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UsersStore{db},
	}
}

func withTx(db *sql.DB, ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	utils.FailOnError(err, "No se pudo crear la transaccion SQL")

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
