package sale

import (
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
)

// The old till sent a 10% bill discount as 3,000 baht labelled "percent";
// read as 3,000% it wiped the bill to net 0.
func TestABillDiscountMustBeAKnownTypeAndAtMostAHundredPercent(t *testing.T) {
	for _, in := range []CreateSaleInput{
		{Discount: 3000, DiscountType: entity.DiscountTypePercent},
		{Discount: 10, DiscountType: "PERCENT"},
	} {
		if _, err := checkSaleInput(in); err == nil {
			t.Errorf("discount %v %q was accepted", in.Discount, in.DiscountType)
		}
	}
	if _, err := checkSaleInput(CreateSaleInput{Discount: 10, DiscountType: entity.DiscountTypePercent}); err != nil {
		t.Fatalf("a 10%% discount was refused: %v", err)
	}
}
