package customer

import (
	"context"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func update(t *testing.T, existing *entity.Customer, req UpdateCustomerRequest) *entity.Customer {
	t.Helper()
	repo := new(testutils.MockCustomerRepository)
	repo.On("GetByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.Anything).Return(nil)

	got, err := NewService(repo).UpdateCustomer(context.Background(), existing.ID.Hex(), req)

	assert.NoError(t, err)
	return got
}

func TestUpdateCanMakeACustomerAMember(t *testing.T) {
	yes := true
	got := update(t, &entity.Customer{ID: primitive.NewObjectID(), FullName: "สมชาย"}, UpdateCustomerRequest{IsMember: &yes})

	assert.True(t, got.IsMember)
	if assert.NotNil(t, got.Membership) {
		assert.Equal(t, entity.TierBronze, got.Membership.Tier)
	}
	assert.NotEmpty(t, got.MemberCode)
}

func TestUpdateCanEndAMembershipAndKeepsItsPoints(t *testing.T) {
	no := false
	member := entity.NewCustomer("สมหญิง", "0812345678", true)
	member.ID = primitive.NewObjectID()
	member.MemberCode = "MB1"
	member.Membership.Points = 120

	got := update(t, member, UpdateCustomerRequest{IsMember: &no})

	assert.False(t, got.IsMember)
	assert.Equal(t, 120, got.Membership.Points)
	assert.Equal(t, "MB1", got.MemberCode)
}

func TestUpdateWithoutIsMemberLeavesItAlone(t *testing.T) {
	member := entity.NewCustomer("สมหญิง", "0812345678", true)
	member.ID = primitive.NewObjectID()

	got := update(t, member, UpdateCustomerRequest{FullName: "สมหญิง ใจดี"})

	assert.True(t, got.IsMember)
	assert.Equal(t, "สมหญิง ใจดี", got.FullName)
}
