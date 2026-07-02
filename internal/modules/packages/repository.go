package packages

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var ErrNotFound = errors.New("package not found")

const packageColumns = `id, name, destination, country, description, days, nights, original_price, current_price, rating, is_promotional, expires_at, active, created_at`

type ListFilter struct {
	RegularOnly     bool
	PromotionalOnly bool
	IncludeExpired  bool
}

type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func scanPackage(row pgx.Row) (Package, error) {
	var p Package
	err := row.Scan(
		&p.ID, &p.Name, &p.Destination, &p.Country, &p.Description,
		&p.Days, &p.Nights, &p.OriginalPrice, &p.CurrentPrice, &p.Rating,
		&p.IsPromotional, &p.ExpiresAt, &p.Active, &p.CreatedAt,
	)
	if err == nil {
		applyExpired(&p)
	}
	return p, err
}

func (r *Repository) FindAll(ctx context.Context, filter ListFilter) ([]Package, error) {
	query := `SELECT ` + packageColumns + ` FROM packages WHERE 1=1`

	if filter.PromotionalOnly {
		query += ` AND is_promotional = TRUE`
		if !filter.IncludeExpired {
			query += ` AND expires_at > NOW()`
		}
	} else if filter.RegularOnly {
		query += ` AND is_promotional = FALSE`
	}
	query += ` ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Package
	for rows.Next() {
		p, err := scanPackage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (Package, error) {
	p, err := scanPackage(r.db.QueryRow(ctx, `SELECT `+packageColumns+` FROM packages WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Package{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) Create(ctx context.Context, dto CreatePackageDTO) (Package, error) {
	days, nights := 1, 0
	if dto.Days != nil {
		days = *dto.Days
	}
	if dto.Nights != nil {
		nights = *dto.Nights
	}
	active := true
	if dto.Active != nil {
		active = *dto.Active
	}
	isPromotional := boolValue(dto.IsPromotional, false)

	p, err := scanPackage(r.db.QueryRow(ctx, `
		INSERT INTO packages (
			name, destination, country, description, days, nights,
			original_price, current_price, is_promotional, expires_at, active
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING `+packageColumns,
		dto.Name, dto.Destination, dto.Country, dto.Description, days, nights,
		dto.OriginalPrice, dto.CurrentPrice, isPromotional, dto.ExpiresAt, active,
	))
	return p, err
}

func (r *Repository) Update(ctx context.Context, id string, dto UpdatePackageDTO, isPromotional bool, expiresAt *time.Time) (Package, error) {
	p, err := scanPackage(r.db.QueryRow(ctx, `
		UPDATE packages SET
			name = COALESCE($2, name),
			destination = COALESCE($3, destination),
			country = COALESCE($4, country),
			description = COALESCE($5, description),
			days = COALESCE($6, days),
			nights = COALESCE($7, nights),
			original_price = COALESCE($8, original_price),
			current_price = COALESCE($9, current_price),
			is_promotional = $10,
			expires_at = $11,
			active = COALESCE($12, active)
		WHERE id = $1
		RETURNING `+packageColumns,
		id, dto.Name, dto.Destination, dto.Country, dto.Description,
		dto.Days, dto.Nights, dto.OriginalPrice, dto.CurrentPrice,
		isPromotional, expiresAt, dto.Active,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Package{}, ErrNotFound
	}
	return p, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM packages WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) recalcRating(ctx context.Context, packageID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE packages SET rating = COALESCE((
			SELECT ROUND(AVG(rating)::numeric, 2) FROM package_reviews WHERE package_id = $1
		), 0) WHERE id = $1
	`, packageID)
	return err
}

func (r *Repository) ListImages(ctx context.Context, packageID string) ([]PackageImage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, image_url, object_key, sort_order FROM package_images
		WHERE package_id = $1 ORDER BY sort_order
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageImage
	for rows.Next() {
		var i PackageImage
		if err := rows.Scan(&i.ID, &i.PackageID, &i.ImageURL, &i.ObjectKey, &i.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (r *Repository) FindImage(ctx context.Context, packageID, imageID string) (PackageImage, error) {
	var i PackageImage
	err := r.db.QueryRow(ctx, `
		SELECT id, package_id, image_url, object_key, sort_order FROM package_images
		WHERE id = $1 AND package_id = $2
	`, imageID, packageID).Scan(&i.ID, &i.PackageID, &i.ImageURL, &i.ObjectKey, &i.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackageImage{}, ErrNotFound
	}
	return i, err
}

func (r *Repository) CreateImage(ctx context.Context, packageID string, dto CreateImageDTO) (PackageImage, error) {
	order := 0
	if dto.SortOrder != nil {
		order = *dto.SortOrder
	}
	var i PackageImage
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_images (package_id, image_url, object_key, sort_order)
		VALUES ($1,$2,$3,$4) RETURNING id, package_id, image_url, object_key, sort_order
	`, packageID, dto.ImageURL, dto.ObjectKey, order).Scan(&i.ID, &i.PackageID, &i.ImageURL, &i.ObjectKey, &i.SortOrder)
	return i, err
}

func (r *Repository) DeleteImage(ctx context.Context, packageID, imageID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM package_images WHERE id = $1 AND package_id = $2`, imageID, packageID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListInclusions(ctx context.Context, packageID string) ([]PackageInclusion, error) {
	return r.listDescriptions(ctx, packageID, "package_inclusions")
}

func (r *Repository) CreateInclusion(ctx context.Context, packageID string, dto CreateInclusionDTO) (PackageInclusion, error) {
	var item PackageInclusion
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_inclusions (package_id, description) VALUES ($1,$2)
		RETURNING id, package_id, description
	`, packageID, dto.Description).Scan(&item.ID, &item.PackageID, &item.Description)
	return item, err
}

func (r *Repository) DeleteInclusion(ctx context.Context, packageID, id string) error {
	return r.deleteSubItem(ctx, "package_inclusions", packageID, id)
}

func (r *Repository) ListRequirements(ctx context.Context, packageID string) ([]PackageRequirement, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, description FROM package_requirements WHERE package_id = $1
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageRequirement
	for rows.Next() {
		var item PackageRequirement
		if err := rows.Scan(&item.ID, &item.PackageID, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateRequirement(ctx context.Context, packageID string, dto CreateRequirementDTO) (PackageRequirement, error) {
	var item PackageRequirement
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_requirements (package_id, description) VALUES ($1,$2)
		RETURNING id, package_id, description
	`, packageID, dto.Description).Scan(&item.ID, &item.PackageID, &item.Description)
	return item, err
}

func (r *Repository) DeleteRequirement(ctx context.Context, packageID, id string) error {
	return r.deleteSubItem(ctx, "package_requirements", packageID, id)
}

func (r *Repository) ListClauses(ctx context.Context, packageID string) ([]PackageClause, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, title, description, sort_order FROM package_clauses
		WHERE package_id = $1 ORDER BY sort_order
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageClause
	for rows.Next() {
		var item PackageClause
		if err := rows.Scan(&item.ID, &item.PackageID, &item.Title, &item.Description, &item.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateClause(ctx context.Context, packageID string, dto CreateClauseDTO) (PackageClause, error) {
	order := 0
	if dto.SortOrder != nil {
		order = *dto.SortOrder
	}
	var item PackageClause
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_clauses (package_id, title, description, sort_order) VALUES ($1,$2,$3,$4)
		RETURNING id, package_id, title, description, sort_order
	`, packageID, dto.Title, dto.Description, order).Scan(
		&item.ID, &item.PackageID, &item.Title, &item.Description, &item.SortOrder,
	)
	return item, err
}

func (r *Repository) DeleteClause(ctx context.Context, packageID, id string) error {
	return r.deleteSubItem(ctx, "package_clauses", packageID, id)
}

func (r *Repository) ListItinerary(ctx context.Context, packageID string) ([]PackageItinerary, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, day_number, title, description FROM package_itinerary
		WHERE package_id = $1 ORDER BY day_number
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageItinerary
	for rows.Next() {
		var item PackageItinerary
		if err := rows.Scan(&item.ID, &item.PackageID, &item.DayNumber, &item.Title, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateItinerary(ctx context.Context, packageID string, dto CreateItineraryDTO) (PackageItinerary, error) {
	var item PackageItinerary
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_itinerary (package_id, day_number, title, description) VALUES ($1,$2,$3,$4)
		RETURNING id, package_id, day_number, title, description
	`, packageID, dto.DayNumber, dto.Title, dto.Description).Scan(
		&item.ID, &item.PackageID, &item.DayNumber, &item.Title, &item.Description,
	)
	return item, err
}

func (r *Repository) DeleteItinerary(ctx context.Context, packageID, id string) error {
	return r.deleteSubItem(ctx, "package_itinerary", packageID, id)
}

func (r *Repository) ListReviews(ctx context.Context, packageID string) ([]PackageReview, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, user_id, rating, comment, reviewed_at FROM package_reviews
		WHERE package_id = $1 ORDER BY reviewed_at DESC
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageReview
	for rows.Next() {
		var item PackageReview
		if err := rows.Scan(&item.ID, &item.PackageID, &item.UserID, &item.Rating, &item.Comment, &item.ReviewedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateReview(ctx context.Context, packageID string, dto CreateReviewDTO) (PackageReview, error) {
	var item PackageReview
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_reviews (package_id, user_id, rating, comment) VALUES ($1,$2,$3,$4)
		RETURNING id, package_id, user_id, rating, comment, reviewed_at
	`, packageID, dto.UserID, dto.Rating, dto.Comment).Scan(
		&item.ID, &item.PackageID, &item.UserID, &item.Rating, &item.Comment, &item.ReviewedAt,
	)
	if err != nil {
		return item, err
	}
	return item, r.recalcRating(ctx, packageID)
}

func (r *Repository) DeleteReview(ctx context.Context, packageID, id string) error {
	if err := r.deleteSubItem(ctx, "package_reviews", packageID, id); err != nil {
		return err
	}
	return r.recalcRating(ctx, packageID)
}

func (r *Repository) ListHotels(ctx context.Context, packageID string) ([]PackageHotel, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, package_id, hotel_name, star_rating, meal_plan, zone, description
		FROM package_hotels WHERE package_id = $1
	`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageHotel
	for rows.Next() {
		var item PackageHotel
		if err := rows.Scan(&item.ID, &item.PackageID, &item.HotelName, &item.StarRating, &item.MealPlan, &item.Zone, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateHotel(ctx context.Context, packageID string, dto CreateHotelDTO) (PackageHotel, error) {
	var item PackageHotel
	err := r.db.QueryRow(ctx, `
		INSERT INTO package_hotels (package_id, hotel_name, star_rating, meal_plan, zone, description)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, package_id, hotel_name, star_rating, meal_plan, zone, description
	`, packageID, dto.HotelName, dto.StarRating, dto.MealPlan, dto.Zone, dto.Description).Scan(
		&item.ID, &item.PackageID, &item.HotelName, &item.StarRating, &item.MealPlan, &item.Zone, &item.Description,
	)
	return item, err
}

func (r *Repository) DeleteHotel(ctx context.Context, packageID, id string) error {
	return r.deleteSubItem(ctx, "package_hotels", packageID, id)
}

func (r *Repository) ListAmenities(ctx context.Context, hotelID string) ([]HotelAmenity, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, hotel_id, name FROM hotel_amenities WHERE hotel_id = $1 ORDER BY name
	`, hotelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HotelAmenity
	for rows.Next() {
		var item HotelAmenity
		if err := rows.Scan(&item.ID, &item.HotelID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateAmenity(ctx context.Context, hotelID string, dto CreateAmenityDTO) (HotelAmenity, error) {
	var item HotelAmenity
	err := r.db.QueryRow(ctx, `
		INSERT INTO hotel_amenities (hotel_id, name) VALUES ($1,$2)
		RETURNING id, hotel_id, name
	`, hotelID, dto.Name).Scan(&item.ID, &item.HotelID, &item.Name)
	return item, err
}

func (r *Repository) DeleteAmenity(ctx context.Context, hotelID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM hotel_amenities WHERE id = $1 AND hotel_id = $2`, id, hotelID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) listDescriptions(ctx context.Context, packageID, table string) ([]PackageInclusion, error) {
	query := fmt.Sprintf(`SELECT id, package_id, description FROM %s WHERE package_id = $1`, table)
	rows, err := r.db.Query(ctx, query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PackageInclusion
	for rows.Next() {
		var item PackageInclusion
		if err := rows.Scan(&item.ID, &item.PackageID, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) deleteSubItem(ctx context.Context, table, packageID, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1 AND package_id = $2`, table)
	tag, err := r.db.Exec(ctx, query, id, packageID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
