package packages

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/httputil"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func includeExpiredQuery(c *gin.Context) bool {
	return c.Query("includeExpired") == "true"
}

func (h *Handler) FindAll(c *gin.Context) {
	filter := ListFilter{
		IncludeExpired: c.Query("includeExpired") == "true",
	}
	if c.Query("isPromotional") == "true" {
		filter.PromotionalOnly = true
	} else {
		filter.RegularOnly = true
	}
	items, err := h.service.FindAll(c.Request.Context(), filter)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) FindOne(c *gin.Context) {
	item, err := h.service.FindByID(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreatePackageDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.Create(c.Request.Context(), dto)
	if err != nil {
		if handlePromotionalError(c, err) {
			return
		}
		httputil.HandleServiceError(c, err, ErrNotFound)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	var dto UpdatePackageDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("id"), dto)
	if err != nil {
		if handlePromotionalError(c, err) {
			return
		}
		if httputil.HandleServiceError(c, err, ErrNotFound) {
			return
		}
		return
	}
	c.JSON(http.StatusOK, item)
}

func handlePromotionalError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, ErrPromotionalRequiresExpiry),
		errors.Is(err, ErrNonPromotionalCannotExpire),
		errors.Is(err, ErrPromotionalExpiryMustBeFuture):
		httputil.JSONError(c, http.StatusBadRequest, err.Error())
		return true
	default:
		return false
	}
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListImages(c *gin.Context) {
	items, err := h.service.ListImages(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateImage(c *gin.Context) {
	packageID := c.Param("id")
	if _, err := c.FormFile("file"); err == nil {
		h.uploadImage(c, packageID)
		return
	}

	var dto CreateImageDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	if dto.ImageURL == "" {
		httputil.JSONError(c, http.StatusBadRequest, "imageUrl is required when not uploading a file")
		return
	}
	item, err := h.service.CreateImage(c.Request.Context(), packageID, dto)
	if err != nil {
		if handleUploadError(c, err) {
			return
		}
		if httputil.HandleServiceError(c, err, ErrNotFound) {
			return
		}
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) uploadImage(c *gin.Context, packageID string) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		httputil.BadRequest(c, err)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		httputil.BadRequest(c, err)
		return
	}
	defer file.Close()

	var sortOrder *int
	if raw := c.PostForm("sortOrder"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			httputil.JSONError(c, http.StatusBadRequest, "sortOrder must be an integer")
			return
		}
		sortOrder = &value
	}

	item, err := h.service.UploadImage(c.Request.Context(), packageID, file, fileHeader.Size, sortOrder)
	if err != nil {
		if handleUploadError(c, err) {
			return
		}
		if httputil.HandleServiceError(c, err, ErrNotFound) {
			return
		}
		return
	}
	c.JSON(http.StatusCreated, item)
}

func handleUploadError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, ErrStorageDisabled):
		httputil.JSONError(c, http.StatusServiceUnavailable, err.Error())
		return true
	case errors.Is(err, ErrInvalidImageType), errors.Is(err, ErrImageTooLarge):
		httputil.JSONError(c, http.StatusBadRequest, err.Error())
		return true
	default:
		return false
	}
}

func (h *Handler) DeleteImage(c *gin.Context) {
	if err := h.service.DeleteImage(c.Request.Context(), c.Param("id"), c.Param("imageId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListInclusions(c *gin.Context) {
	items, err := h.service.ListInclusions(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateInclusion(c *gin.Context) {
	var dto CreateInclusionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateInclusion(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteInclusion(c *gin.Context) {
	if err := h.service.DeleteInclusion(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListRequirements(c *gin.Context) {
	items, err := h.service.ListRequirements(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateRequirement(c *gin.Context) {
	var dto CreateRequirementDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateRequirement(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteRequirement(c *gin.Context) {
	if err := h.service.DeleteRequirement(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListClauses(c *gin.Context) {
	items, err := h.service.ListClauses(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateClause(c *gin.Context) {
	var dto CreateClauseDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateClause(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteClause(c *gin.Context) {
	if err := h.service.DeleteClause(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListItinerary(c *gin.Context) {
	items, err := h.service.ListItinerary(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateItinerary(c *gin.Context) {
	var dto CreateItineraryDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateItinerary(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteItinerary(c *gin.Context) {
	if err := h.service.DeleteItinerary(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListReviews(c *gin.Context) {
	items, err := h.service.ListReviews(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateReview(c *gin.Context) {
	var dto CreateReviewDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateReview(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteReview(c *gin.Context) {
	if err := h.service.DeleteReview(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListHotels(c *gin.Context) {
	items, err := h.service.ListHotels(c.Request.Context(), c.Param("id"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateHotel(c *gin.Context) {
	var dto CreateHotelDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateHotel(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteHotel(c *gin.Context) {
	if err := h.service.DeleteHotel(c.Request.Context(), c.Param("id"), c.Param("hotelId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListAmenities(c *gin.Context) {
	items, err := h.service.ListAmenities(c.Request.Context(), c.Param("id"), c.Param("hotelId"), includeExpiredQuery(c))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateAmenity(c *gin.Context) {
	var dto CreateAmenityDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateAmenity(c.Request.Context(), c.Param("hotelId"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteAmenity(c *gin.Context) {
	if err := h.service.DeleteAmenity(c.Request.Context(), c.Param("hotelId"), c.Param("amenityId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}
