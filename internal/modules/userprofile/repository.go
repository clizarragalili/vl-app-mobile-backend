package userprofile

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var ErrNotFound = errors.New("user profile not found")

const profileColumns = `
	id, user_id, phone, birth_date, nationality, passport, address, city, state, country,
	postal_code, profile_photo_url, profile_complete, updated_at, longitude, latitude,
	altitude, location_precision, location_accuracy, altitude_accuracy, heading, speed,
	location_timestamp, location_provider
`

type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func scanProfile(row pgx.Row) (UserProfile, error) {
	var p UserProfile
	err := row.Scan(
		&p.ID, &p.UserID, &p.Phone, &p.BirthDate, &p.Nationality, &p.Passport,
		&p.Address, &p.City, &p.State, &p.Country, &p.PostalCode, &p.ProfilePhotoURL,
		&p.ProfileComplete, &p.UpdatedAt, &p.Longitude, &p.Latitude, &p.Altitude,
		&p.LocationPrecision, &p.LocationAccuracy, &p.AltitudeAccuracy, &p.Heading,
		&p.Speed, &p.LocationTimestamp, &p.LocationProvider,
	)
	return p, err
}

func (r *Repository) FindAll(ctx context.Context) ([]UserProfile, error) {
	rows, err := r.db.Query(ctx, `SELECT `+profileColumns+` FROM user_profiles ORDER BY updated_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	defer rows.Close()

	var items []UserProfile
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (UserProfile, error) {
	p, err := scanProfile(r.db.QueryRow(ctx, `SELECT `+profileColumns+` FROM user_profiles WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return UserProfile{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) FindByUserID(ctx context.Context, userID string) (UserProfile, error) {
	p, err := scanProfile(r.db.QueryRow(ctx, `SELECT `+profileColumns+` FROM user_profiles WHERE user_id = $1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return UserProfile{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) CreateDefault(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_profiles (user_id, profile_complete)
		VALUES ($1, FALSE)
	`, userID)
	if err != nil {
		return fmt.Errorf("create default profile: %w", err)
	}
	return nil
}

func (r *Repository) CreateDefaultTx(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO user_profiles (user_id, profile_complete)
		VALUES ($1, FALSE)
	`, userID)
	if err != nil {
		return fmt.Errorf("create default profile: %w", err)
	}
	return nil
}

func (r *Repository) Create(ctx context.Context, dto CreateUserProfileDTO) (UserProfile, error) {
	complete := false
	if dto.ProfileComplete != nil {
		complete = *dto.ProfileComplete
	}

	p, err := scanProfile(r.db.QueryRow(ctx, `
		INSERT INTO user_profiles (
			user_id, phone, birth_date, nationality, passport, address, city, state, country,
			postal_code, profile_photo_url, profile_complete, longitude, latitude, altitude,
			location_precision, location_accuracy, altitude_accuracy, heading, speed,
			location_timestamp, location_provider
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)
		RETURNING `+profileColumns,
		dto.UserID, dto.Phone, dto.BirthDate, dto.Nationality, dto.Passport, dto.Address,
		dto.City, dto.State, dto.Country, dto.PostalCode, dto.ProfilePhotoURL, complete,
		dto.Longitude, dto.Latitude, dto.Altitude, dto.LocationPrecision, dto.LocationAccuracy,
		dto.AltitudeAccuracy, dto.Heading, dto.Speed, dto.LocationTimestamp, dto.LocationProvider,
	))
	if err != nil {
		return UserProfile{}, fmt.Errorf("create profile: %w", err)
	}
	return p, nil
}

func (r *Repository) Update(ctx context.Context, id string, dto UpdateUserProfileDTO) (UserProfile, error) {
	p, err := scanProfile(r.db.QueryRow(ctx, `
		UPDATE user_profiles SET
			phone = COALESCE($2, phone),
			birth_date = COALESCE($3, birth_date),
			nationality = COALESCE($4, nationality),
			passport = COALESCE($5, passport),
			address = COALESCE($6, address),
			city = COALESCE($7, city),
			state = COALESCE($8, state),
			country = COALESCE($9, country),
			postal_code = COALESCE($10, postal_code),
			profile_photo_url = COALESCE($11, profile_photo_url),
			profile_complete = COALESCE($12, profile_complete),
			longitude = COALESCE($13, longitude),
			latitude = COALESCE($14, latitude),
			altitude = COALESCE($15, altitude),
			location_precision = COALESCE($16, location_precision),
			location_accuracy = COALESCE($17, location_accuracy),
			altitude_accuracy = COALESCE($18, altitude_accuracy),
			heading = COALESCE($19, heading),
			speed = COALESCE($20, speed),
			location_timestamp = COALESCE($21, location_timestamp),
			location_provider = COALESCE($22, location_provider),
			updated_at = NOW()
		WHERE id = $1
		RETURNING `+profileColumns,
		id, dto.Phone, dto.BirthDate, dto.Nationality, dto.Passport, dto.Address,
		dto.City, dto.State, dto.Country, dto.PostalCode, dto.ProfilePhotoURL,
		dto.ProfileComplete, dto.Longitude, dto.Latitude, dto.Altitude,
		dto.LocationPrecision, dto.LocationAccuracy, dto.AltitudeAccuracy,
		dto.Heading, dto.Speed, dto.LocationTimestamp, dto.LocationProvider,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return UserProfile{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM user_profiles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
