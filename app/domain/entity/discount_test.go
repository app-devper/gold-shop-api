package entity

import "testing"

func TestValidateDiscount(t *testing.T) {
	cases := []struct {
		amount float64
		kind   DiscountType
		ok     bool
	}{
		{0, "", true},
		{500, DiscountTypeAmount, true},
		{10, DiscountTypePercent, true},
		{100, DiscountTypePercent, true},
		{3000, DiscountTypePercent, false},
		{-1, DiscountTypeAmount, false},
		{10, "PERCENT", false},
	}
	for _, c := range cases {
		if err := ValidateDiscount(c.amount, c.kind); (err == nil) != c.ok {
			t.Errorf("ValidateDiscount(%v, %q) = %v, want ok=%v", c.amount, c.kind, err, c.ok)
		}
	}
}
