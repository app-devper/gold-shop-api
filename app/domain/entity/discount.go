package entity

import (
	"errors"
	"fmt"
)

const maxDiscountPercent = 100

// ValidateDiscount refuses a discount the totals would misread: a negative
// one, an unknown type (it would silently count as baht), or a percent over
// 100 (the old till sent baht labelled "percent", which wiped bills to 0).
func ValidateDiscount(amount float64, kind DiscountType) error {
	if amount < 0 {
		return errors.New("discount cannot be negative")
	}
	switch kind {
	case "", DiscountTypeAmount:
		return nil
	case DiscountTypePercent:
		if amount > maxDiscountPercent {
			return fmt.Errorf("a percent discount cannot exceed %d", maxDiscountPercent)
		}
		return nil
	default:
		return fmt.Errorf("unknown discount type %q", kind)
	}
}
