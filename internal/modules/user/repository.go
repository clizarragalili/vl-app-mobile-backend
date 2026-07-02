package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var ErrNotFound = errors.New("user not found")

const userSelectColumns = `
	id, full_name, email, auth_provider, provider_id,
	is_email_private, email_verified, accepts_cookies, membership_points,
	accepts_terms, terms_accepted_at, registered_at, last_access_at, active
`

// Repository acceso a datos de usuarios.
type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.FullName, &u.Email, &u.AuthProvider, &u.ProviderID,
		&u.IsEmailPrivate, &u.EmailVerified, &u.AcceptsCookies, &u.MembershipPoints,
		&u.AcceptsTerms, &u.TermsAcceptedAt, &u.RegisteredAt, &u.LastAccessAt, &u.Active,
	)
	return u, err
}

func (r *Repository) FindAll(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+userSelectColumns+`
		FROM users
		ORDER BY registered_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		SELECT `+userSelectColumns+`
		FROM users WHERE id = $1
	`, id))

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}

	return u, nil
}

func (r *Repository) Create(ctx context.Context, dto CreateUserDTO) (User, error) {
	return r.create(ctx, r.db, dto)
}

func (r *Repository) CreateTx(ctx context.Context, tx pgx.Tx, dto CreateUserDTO) (User, error) {
	return r.create(ctx, tx, dto)
}

func (r *Repository) create(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, dto CreateUserDTO) (User, error) {
	authProvider := dto.AuthProvider
	if authProvider == "" {
		authProvider = "email"
	}

	var passwordHash *string
	if dto.Password != nil && *dto.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*dto.Password), bcrypt.DefaultCost)
		if err != nil {
			return User{}, fmt.Errorf("hash password: %w", err)
		}
		hashed := string(hash)
		passwordHash = &hashed
	}

	var termsAcceptedAt *time.Time
	if dto.AcceptsTerms {
		now := time.Now().UTC()
		termsAcceptedAt = &now
	}

	u, err := scanUser(q.QueryRow(ctx, `
		INSERT INTO users (
			full_name, email, password_hash, auth_provider, provider_id,
			accepts_terms, terms_accepted_at, accepts_cookies
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+userSelectColumns,
		dto.FullName,
		dto.Email,
		passwordHash,
		authProvider,
		dto.ProviderID,
		dto.AcceptsTerms,
		termsAcceptedAt,
		dto.AcceptsCookies,
	))

	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return u, nil
}

func (r *Repository) MarkEmailVerified(ctx context.Context, id string) (User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		UPDATE users
		SET email_verified = TRUE
		WHERE id = $1
		RETURNING `+userSelectColumns, id))

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("verify email: %w", err)
	}
	return u, nil
}

func (r *Repository) Update(ctx context.Context, id string, dto UpdateUserDTO) (User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		UPDATE users
		SET
			full_name = COALESCE($2, full_name),
			email = COALESCE($3, email),
			is_email_private = COALESCE($4, is_email_private),
			accepts_cookies = COALESCE($5, accepts_cookies),
			active = COALESCE($6, active)
		WHERE id = $1
		RETURNING `+userSelectColumns,
		id, dto.FullName, dto.Email, dto.IsEmailPrivate, dto.AcceptsCookies, dto.Active,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}

	return u, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AuthUser datos mínimos para autenticación.
type AuthUser struct {
	ID            string
	FullName      string
	Email         string
	PasswordHash  *string
	Active        bool
	AuthProvider  string
	EmailVerified bool
}

func (r *Repository) FindByEmailForAuth(ctx context.Context, email string) (AuthUser, error) {
	var u AuthUser
	err := r.db.QueryRow(ctx, `
		SELECT id, full_name, email, password_hash, active, auth_provider, email_verified
		FROM users WHERE email = $1
	`, email).Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.Active, &u.AuthProvider, &u.EmailVerified)

	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, ErrNotFound
	}
	if err != nil {
		return AuthUser{}, fmt.Errorf("find user for auth: %w", err)
	}
	return u, nil
}

func (r *Repository) TouchLastAccess(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET last_access_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("touch last access: %w", err)
	}
	return nil
}
