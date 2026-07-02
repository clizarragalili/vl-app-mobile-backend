package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var ErrNotFound = errors.New("payment not found")

const paymentColumns = `
	id, user_id, booking_id, package_id, description, amount,
	currency_id, status_id, payment_reference, paid_at, created_at
`

type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func scanPayment(row pgx.Row) (Payment, error) {
	var p Payment
	err := row.Scan(
		&p.ID, &p.UserID, &p.BookingID, &p.PackageID, &p.Description, &p.Amount,
		&p.CurrencyID, &p.StatusID, &p.PaymentReference, &p.PaidAt, &p.CreatedAt,
	)
	return p, err
}

func (r *Repository) FindAll(ctx context.Context) ([]Payment, error) {
	rows, err := r.db.Query(ctx, `SELECT `+paymentColumns+` FROM payment_history ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	var items []Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (Payment, error) {
	p, err := scanPayment(r.db.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payment_history WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) FindByUserID(ctx context.Context, userID string) ([]Payment, error) {
	rows, err := r.db.Query(ctx, `SELECT `+paymentColumns+` FROM payment_history WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) FindByBookingID(ctx context.Context, bookingID string) ([]Payment, error) {
	rows, err := r.db.Query(ctx, `SELECT `+paymentColumns+` FROM payment_history WHERE booking_id = $1 ORDER BY created_at DESC`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) Create(ctx context.Context, dto CreatePaymentDTO) (Payment, error) {
	p, err := scanPayment(r.db.QueryRow(ctx, `
		INSERT INTO payment_history (
			user_id, booking_id, package_id, description, amount,
			currency_id, status_id, payment_reference, paid_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING `+paymentColumns,
		dto.UserID, dto.BookingID, dto.PackageID, dto.Description, dto.Amount,
		dto.CurrencyID, dto.StatusID, dto.PaymentReference, dto.PaidAt,
	))
	return p, err
}

func (r *Repository) Update(ctx context.Context, id string, dto UpdatePaymentDTO) (Payment, error) {
	p, err := scanPayment(r.db.QueryRow(ctx, `
		UPDATE payment_history SET
			description = COALESCE($2, description),
			amount = COALESCE($3, amount),
			currency_id = COALESCE($4, currency_id),
			status_id = COALESCE($5, status_id),
			payment_reference = COALESCE($6, payment_reference),
			paid_at = COALESCE($7, paid_at)
		WHERE id = $1
		RETURNING `+paymentColumns,
		id, dto.Description, dto.Amount, dto.CurrencyID, dto.StatusID, dto.PaymentReference, dto.PaidAt,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM payment_history WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
