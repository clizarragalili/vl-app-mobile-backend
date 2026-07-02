package packages

import (
	"errors"
	"time"
)

var (
	ErrPromotionalRequiresExpiry     = errors.New("promotional packages require expiresAt")
	ErrNonPromotionalCannotExpire    = errors.New("non-promotional packages cannot have expiresAt")
	ErrPromotionalExpiryMustBeFuture = errors.New("expiresAt must be in the future")
)

func validatePromotionalForRead(p Package, includeExpired bool) error {
	if !p.IsPromotional || includeExpired {
		return nil
	}
	if p.Expired {
		return ErrNotFound
	}
	return nil
}

func validatePromotional(isPromotional bool, expiresAt *time.Time) error {
	if isPromotional {
		if expiresAt == nil {
			return ErrPromotionalRequiresExpiry
		}
		if !expiresAt.UTC().After(time.Now().UTC()) {
			return ErrPromotionalExpiryMustBeFuture
		}
		return nil
	}
	if expiresAt != nil {
		return ErrNonPromotionalCannotExpire
	}
	return nil
}

func applyExpired(p *Package) {
	p.Expired = p.IsPromotional && p.ExpiresAt != nil && time.Now().UTC().After(p.ExpiresAt.UTC())
}

func boolValue(v *bool, fallback bool) bool {
	if v == nil {
		return fallback
	}
	return *v
}
