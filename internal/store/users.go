package store

import (
	"api/internal/utils"
	"context"
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type userKey string

const userCtx userKey = "user"

type UsersStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UsersStore {
	return &UsersStore{db: db}
}

type User struct {
	ID        string   `json:"id"`
	CompanyID string   `json:"companyID"`
	Email     string   `json:"email"`
	Password  password `json:"-"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Phone     string   `json:"phone"`
	IsActive  bool     `json:"is_active"`
	LastLogin string   `json:"last_login"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	utils.FailOnError(err, "No se pudo generar el hash del pass")

	p.text = &text
	p.hash = hash

	return nil
}

func (p *password) Compare(text string) error {
	return bcrypt.CompareHashAndPassword(p.hash, []byte(text))
}

func (s *UsersStore) CreateAndInvite(ctx context.Context, user *User, token string, expTime time.Duration) error {
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		if err := s.Create(ctx, tx, user); err != nil {
			return err
		}

		return nil
	})
}

func (s *UsersStore) Create(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `
	INSERT INTO public.users
	(company_id, email, password_hash, first_name, last_name, phone, is_active, email_verified, last_login)
	VALUES($1, $2, $3, $4, $5, $6, true, false, null) returning id, created_at, updated_at;
	`

	err := tx.QueryRowContext(ctx, query, user.CompanyID, user.Email, user.Password.hash, user.FirstName, user.LastName, user.Phone).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return err
	}

	return nil
}

func (s *UsersStore) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `
	select id, email, password_hash, created_at from users where email = $1 and is_active = true;
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	user := &User{}
	err := s.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.Password.hash, &user.CreatedAt)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	return user, nil
}
func (s *UsersStore) GetById(ctx context.Context, userID string) (*User, error) {
	query := `
		SELECT id,  email, password_hash FROM users
		WHERE id = $1 AND is_active = true
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	user := &User{}
	err := s.db.QueryRowContext(
		ctx,
		query,
		userID,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Password.hash,
	)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	return user, nil
}
