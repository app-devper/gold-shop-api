package pawn

import (
	"context"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// The repositories have no expectations: a lookup panics, so these prove the
// input is refused before the database is touched.
func TestCreatePawnRefusesTermsThatAreNotPositive(t *testing.T) {
	valid := CreatePawnInput{CustomerID: primitive.NewObjectID(), Principal: 10000, InterestRate: 2, TermMonths: 4}
	cases := map[string]func(CreatePawnInput) CreatePawnInput{
		"zero principal":     func(in CreatePawnInput) CreatePawnInput { in.Principal = 0; return in },
		"negative principal": func(in CreatePawnInput) CreatePawnInput { in.Principal = -1; return in },
		"negative rate":      func(in CreatePawnInput) CreatePawnInput { in.InterestRate = -2; return in },
		"zero term":          func(in CreatePawnInput) CreatePawnInput { in.TermMonths = 0; return in },
		"no customer":        func(in CreatePawnInput) CreatePawnInput { in.CustomerID = primitive.NilObjectID; return in },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			service := NewService(new(testutils.MockPawnRepository), new(testutils.MockBranchRepository), nil)

			pawn, err := service.Create(context.Background(), change(valid))

			assert.Nil(t, pawn)
			assert.Error(t, err)
		})
	}
}

func TestExtendRefusesMonthsThatAreNotPositive(t *testing.T) {
	for _, months := range []int{0, -6} {
		service := NewService(new(testutils.MockPawnRepository), nil, nil)

		pawn, err := service.Extend(context.Background(), primitive.NewObjectID(), months)

		assert.Nil(t, pawn)
		assert.Error(t, err, "months=%d", months)
	}
}

func TestPayInterestRefusesAnAmountThatIsNotPositive(t *testing.T) {
	for _, amount := range []float64{0, -500} {
		service := NewService(new(testutils.MockPawnRepository), nil, nil)

		pawn, err := service.PayInterest(context.Background(), primitive.NewObjectID(), amount, primitive.NewObjectID())

		assert.Nil(t, pawn)
		assert.Error(t, err, "amount=%v", amount)
	}
}

func TestRedeemRefusesNegativeInterestOrDiscount(t *testing.T) {
	cases := map[string][2]float64{"negative interest": {-9000, 0}, "negative discount": {100, -50}}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			service := NewService(new(testutils.MockPawnRepository), nil, nil)

			pawn, err := service.Redeem(context.Background(), primitive.NewObjectID(), c[0], c[1], primitive.NewObjectID())

			assert.Nil(t, pawn)
			assert.Error(t, err)
		})
	}
}

func TestRedeemRefusesADiscountAbovePrincipalAndInterest(t *testing.T) {
	id := primitive.NewObjectID()
	pawns := new(testutils.MockPawnRepository)
	pawns.On("GetByID", context.Background(), id).Return(&entity.Pawn{ID: id, Principal: 10000, Status: entity.PawnStatusActive}, nil)

	pawn, err := NewService(pawns, nil, nil).Redeem(context.Background(), id, 1, 999999, primitive.NewObjectID())

	assert.Nil(t, pawn)
	assert.Error(t, err)
	pawns.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}
