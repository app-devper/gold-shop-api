package gold_saving

import (
	"context"
	"errors"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Without a price the statement would value a funded account at 0 baht and
// show a 100% loss; it must say the price is unavailable instead.
func TestStatementRefusesWithoutAGoldPrice(t *testing.T) {
	cases := map[string]func(*testutils.MockGoldPriceRepository){
		"price lookup fails": func(m *testutils.MockGoldPriceRepository) {
			m.On("GetCurrent", context.Background()).Return(nil, errors.New("timeout"))
		},
		"price is zero": func(m *testutils.MockGoldPriceRepository) {
			m.On("GetCurrent", context.Background()).Return(&entity.GoldPrice{}, nil)
		},
	}
	for name, price := range cases {
		t.Run(name, func(t *testing.T) {
			id := primitive.NewObjectID()
			savings := new(testutils.MockGoldSavingRepository)
			savings.On("GetByID", context.Background(), id).Return(&entity.GoldSaving{ID: id, GoldWeight: 10, Status: entity.GoldSavingStatusActive}, nil)
			prices := new(testutils.MockGoldPriceRepository)
			price(prices)

			statement, err := NewService(savings, prices, nil, nil).GetStatement(context.Background(), id)

			assert.Nil(t, statement)
			assert.Error(t, err)
		})
	}
}
