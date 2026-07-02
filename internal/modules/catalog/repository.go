package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var (
	ErrCurrencyNotFound = errors.New("currency not found")
	ErrStatusNotFound   = errors.New("payment status not found")
)

type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAllCurrencies(ctx context.Context) ([]Currency, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, symbol, decimal_places, active, created_at
		FROM currencies ORDER BY code
	`)
	if err != nil {
		return nil, fmt.Errorf("list currencies: %w", err)
	}
	defer rows.Close()

	var items []Currency
	for rows.Next() {
		var c Currency
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Symbol, &c.DecimalPlaces, &c.Active, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *Repository) FindCurrencyByID(ctx context.Context, id string) (Currency, error) {
	var c Currency
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, symbol, decimal_places, active, created_at
		FROM currencies WHERE id = $1
	`, id).Scan(&c.ID, &c.Code, &c.Name, &c.Symbol, &c.DecimalPlaces, &c.Active, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Currency{}, ErrCurrencyNotFound
	}
	return c, err
}

func (r *Repository) CreateCurrency(ctx context.Context, dto CreateCurrencyDTO) (Currency, error) {
	decimalPlaces := int16(2)
	if dto.DecimalPlaces != nil {
		decimalPlaces = *dto.DecimalPlaces
	}
	active := true
	if dto.Active != nil {
		active = *dto.Active
	}

	var c Currency
	err := r.db.QueryRow(ctx, `
		INSERT INTO currencies (code, name, symbol, decimal_places, active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, code, name, symbol, decimal_places, active, created_at
	`, dto.Code, dto.Name, dto.Symbol, decimalPlaces, active).Scan(
		&c.ID, &c.Code, &c.Name, &c.Symbol, &c.DecimalPlaces, &c.Active, &c.CreatedAt,
	)
	return c, err
}

func (r *Repository) UpdateCurrency(ctx context.Context, id string, dto UpdateCurrencyDTO) (Currency, error) {
	var c Currency
	err := r.db.QueryRow(ctx, `
		UPDATE currencies SET
			name = COALESCE($2, name),
			symbol = COALESCE($3, symbol),
			decimal_places = COALESCE($4, decimal_places),
			active = COALESCE($5, active)
		WHERE id = $1
		RETURNING id, code, name, symbol, decimal_places, active, created_at
	`, id, dto.Name, dto.Symbol, dto.DecimalPlaces, dto.Active).Scan(
		&c.ID, &c.Code, &c.Name, &c.Symbol, &c.DecimalPlaces, &c.Active, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Currency{}, ErrCurrencyNotFound
	}
	return c, err
}

func (r *Repository) FindAllPaymentStatuses(ctx context.Context) ([]PaymentStatus, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, description FROM payment_statuses ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list payment statuses: %w", err)
	}
	defer rows.Close()

	var items []PaymentStatus
	for rows.Next() {
		var s PaymentStatus
		if err := rows.Scan(&s.ID, &s.Name, &s.Description); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *Repository) FindPaymentStatusByID(ctx context.Context, id int) (PaymentStatus, error) {
	var s PaymentStatus
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description FROM payment_statuses WHERE id = $1
	`, id).Scan(&s.ID, &s.Name, &s.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentStatus{}, ErrStatusNotFound
	}
	return s, err
}
