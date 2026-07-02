package packages

import (
	"bytes"
	"context"
	"io"
	"log/slog"

	"github.com/viajeslili/vlapp/internal/common/storage"
)

type Service struct {
	repo    *Repository
	storage *storage.Store
}

func NewService(repo *Repository, store *storage.Store) *Service {
	return &Service{repo: repo, storage: store}
}

func (s *Service) FindAll(ctx context.Context, filter ListFilter) ([]Package, error) {
	return s.repo.FindAll(ctx, filter)
}

func (s *Service) FindByID(ctx context.Context, id string, includeExpired bool) (Package, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Package{}, err
	}
	if err := validatePromotionalForRead(p, includeExpired); err != nil {
		return Package{}, err
	}
	return p, nil
}

func (s *Service) ensureReadablePackage(ctx context.Context, id string, includeExpired bool) error {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return validatePromotionalForRead(p, includeExpired)
}

func (s *Service) Create(ctx context.Context, dto CreatePackageDTO) (Package, error) {
	isPromotional := boolValue(dto.IsPromotional, false)
	if err := validatePromotional(isPromotional, dto.ExpiresAt); err != nil {
		return Package{}, err
	}
	return s.repo.Create(ctx, dto)
}

func (s *Service) Update(ctx context.Context, id string, dto UpdatePackageDTO) (Package, error) {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Package{}, err
	}

	isPromotional := existing.IsPromotional
	if dto.IsPromotional != nil {
		isPromotional = *dto.IsPromotional
	}

	expiresAt := existing.ExpiresAt
	if dto.ExpiresAt != nil {
		expiresAt = dto.ExpiresAt
	} else if dto.IsPromotional != nil && !*dto.IsPromotional {
		expiresAt = nil
	}

	if err := validatePromotional(isPromotional, expiresAt); err != nil {
		return Package{}, err
	}

	return s.repo.Update(ctx, id, dto, isPromotional, expiresAt)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) ListImages(ctx context.Context, packageID string, includeExpired bool) ([]PackageImage, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListImages(ctx, packageID)
}

func (s *Service) CreateImage(ctx context.Context, packageID string, dto CreateImageDTO) (PackageImage, error) {
	if dto.ImageURL == "" {
		return PackageImage{}, ErrInvalidImageType
	}
	return s.repo.CreateImage(ctx, packageID, dto)
}

func (s *Service) UploadImage(ctx context.Context, packageID string, r io.Reader, size int64, sortOrder *int) (PackageImage, error) {
	if s.storage == nil || !s.storage.Enabled() {
		return PackageImage{}, ErrStorageDisabled
	}

	contentType, prefix, err := readImageContentType(r)
	if err != nil {
		return PackageImage{}, err
	}
	if err := validateImageUpload(contentType, size, s.storage.MaxUploadBytes()); err != nil {
		return PackageImage{}, err
	}

	key := s.storage.PackageImageKey(packageID, imageExtForContentType(contentType))
	body := io.MultiReader(bytes.NewReader(prefix), r)
	url, err := s.storage.Upload(ctx, key, body, contentType)
	if err != nil {
		return PackageImage{}, err
	}

	return s.repo.CreateImage(ctx, packageID, CreateImageDTO{
		ImageURL:  url,
		ObjectKey: &key,
		SortOrder: sortOrder,
	})
}

func (s *Service) DeleteImage(ctx context.Context, packageID, imageID string) error {
	image, err := s.repo.FindImage(ctx, packageID, imageID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteImage(ctx, packageID, imageID); err != nil {
		return err
	}
	if image.ObjectKey != nil && s.storage != nil && s.storage.Enabled() {
		if err := s.storage.Delete(ctx, *image.ObjectKey); err != nil {
			slog.Warn("[storage] no se pudo eliminar imagen de S3", "key", *image.ObjectKey, "error", err)
		}
	}
	return nil
}

func (s *Service) ListInclusions(ctx context.Context, packageID string, includeExpired bool) ([]PackageInclusion, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListInclusions(ctx, packageID)
}

func (s *Service) CreateInclusion(ctx context.Context, packageID string, dto CreateInclusionDTO) (PackageInclusion, error) {
	return s.repo.CreateInclusion(ctx, packageID, dto)
}

func (s *Service) DeleteInclusion(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteInclusion(ctx, packageID, id)
}

func (s *Service) ListRequirements(ctx context.Context, packageID string, includeExpired bool) ([]PackageRequirement, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListRequirements(ctx, packageID)
}

func (s *Service) CreateRequirement(ctx context.Context, packageID string, dto CreateRequirementDTO) (PackageRequirement, error) {
	return s.repo.CreateRequirement(ctx, packageID, dto)
}

func (s *Service) DeleteRequirement(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteRequirement(ctx, packageID, id)
}

func (s *Service) ListClauses(ctx context.Context, packageID string, includeExpired bool) ([]PackageClause, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListClauses(ctx, packageID)
}

func (s *Service) CreateClause(ctx context.Context, packageID string, dto CreateClauseDTO) (PackageClause, error) {
	return s.repo.CreateClause(ctx, packageID, dto)
}

func (s *Service) DeleteClause(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteClause(ctx, packageID, id)
}

func (s *Service) ListItinerary(ctx context.Context, packageID string, includeExpired bool) ([]PackageItinerary, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListItinerary(ctx, packageID)
}

func (s *Service) CreateItinerary(ctx context.Context, packageID string, dto CreateItineraryDTO) (PackageItinerary, error) {
	return s.repo.CreateItinerary(ctx, packageID, dto)
}

func (s *Service) DeleteItinerary(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteItinerary(ctx, packageID, id)
}

func (s *Service) ListReviews(ctx context.Context, packageID string, includeExpired bool) ([]PackageReview, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListReviews(ctx, packageID)
}

func (s *Service) CreateReview(ctx context.Context, packageID string, dto CreateReviewDTO) (PackageReview, error) {
	return s.repo.CreateReview(ctx, packageID, dto)
}

func (s *Service) DeleteReview(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteReview(ctx, packageID, id)
}

func (s *Service) ListHotels(ctx context.Context, packageID string, includeExpired bool) ([]PackageHotel, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListHotels(ctx, packageID)
}

func (s *Service) CreateHotel(ctx context.Context, packageID string, dto CreateHotelDTO) (PackageHotel, error) {
	return s.repo.CreateHotel(ctx, packageID, dto)
}

func (s *Service) DeleteHotel(ctx context.Context, packageID, id string) error {
	return s.repo.DeleteHotel(ctx, packageID, id)
}

func (s *Service) ListAmenities(ctx context.Context, packageID, hotelID string, includeExpired bool) ([]HotelAmenity, error) {
	if err := s.ensureReadablePackage(ctx, packageID, includeExpired); err != nil {
		return nil, err
	}
	return s.repo.ListAmenities(ctx, hotelID)
}

func (s *Service) CreateAmenity(ctx context.Context, hotelID string, dto CreateAmenityDTO) (HotelAmenity, error) {
	return s.repo.CreateAmenity(ctx, hotelID, dto)
}

func (s *Service) DeleteAmenity(ctx context.Context, hotelID, id string) error {
	return s.repo.DeleteAmenity(ctx, hotelID, id)
}
