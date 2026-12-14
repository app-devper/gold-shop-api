package sale

import (
	"context"
	"strings"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// refusedBeforeAnyRepo builds a service whose repositories have no
// expectations: any lookup panics, so a passing test proves the input was
// refused before the database was touched.
func refusedBeforeAnyRepo() *Service {
	return NewService(new(testutils.MockSaleRepository), new(testutils.MockProductRepository),
		new(testutils.MockProductItemRepository), new(testutils.MockGoldPriceRepository),
		new(testutils.MockStockLogRepository), new(testutils.MockCustomerRepository),
		new(testutils.MockBranchRepository), new(testutils.MockUserRepository),
		new(testutils.MockTransactionManager))
}

func TestCreateSaleRefusesBadInput(t *testing.T) {
	item := primitive.NewObjectID().Hex()
	product := primitive.NewObjectID().Hex()
	cases := map[string]CreateSaleInput{
		"negative points":    {PointsUsed: -100, SaleType: entity.SaleTypeSell},
		"malformed customer": {CustomerID: "abc", SaleType: entity.SaleTypeSell},
		"one item on two lines": {SaleType: entity.SaleTypeSell, Items: []SaleItemInput{
			{ProductID: product, ProductItemID: item}, {ProductID: product, ProductItemID: item},
		}},
		"one item on two lines, different case": {SaleType: entity.SaleTypeSell, Items: []SaleItemInput{
			{ProductID: product, ProductItemID: item}, {ProductID: product, ProductItemID: strings.ToUpper(item)},
		}},
		"points without a customer": {PointsUsed: 100, SaleType: entity.SaleTypeSell},
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			sale, err := refusedBeforeAnyRepo().Create(context.Background(), input)

			assert.Nil(t, sale)
			assert.Error(t, err)
		})
	}
}
