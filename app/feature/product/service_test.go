package product

import (
	"context"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var available = []entity.ProductStatus{entity.ProductStatusAvailable}

func TestListProductsFindsAProductByAScannedBarcode(t *testing.T) {
	ctx := context.Background()
	branch := primitive.NewObjectID()
	ring := &entity.Product{ID: primitive.NewObjectID(), BranchID: branch, Kind: entity.KindOrnament, IsActive: true}
	piece := &entity.ProductItem{ID: primitive.NewObjectID(), ProductID: ring.ID, BranchID: branch, Barcode: "BC-001", Status: entity.ProductStatusAvailable}
	products, items := new(testutils.MockProductRepository), new(testutils.MockProductItemRepository)
	products.On("GetByBranchID", ctx, branch, entity.ProductKind(""), "BC-001", 50, 0).Return([]*entity.Product{}, nil)
	products.On("GetByID", ctx, ring.ID).Return(ring, nil)
	items.On("GetByBarcode", ctx, "BC-001").Return(piece, nil)
	items.On("GetByProductIDs", ctx, []primitive.ObjectID{ring.ID}, available).Return([]*entity.ProductItem{piece}, nil)

	got, err := NewService(products, items, nil, nil).ListProducts(ctx, ListProductsInput{BranchID: branch, Search: "BC-001"})

	assert.NoError(t, err)
	if assert.Len(t, got, 1) {
		assert.Equal(t, ring.ID, got[0].ID)
		assert.Len(t, got[0].Items, 1)
	}
	products.AssertNotCalled(t, "GetByBranchID", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestListProductsIgnoresABarcodeFromAnotherBranch(t *testing.T) {
	ctx := context.Background()
	branch := primitive.NewObjectID()
	piece := &entity.ProductItem{ID: primitive.NewObjectID(), ProductID: primitive.NewObjectID(), BranchID: primitive.NewObjectID(), Barcode: "BC-001"}
	products, items := new(testutils.MockProductRepository), new(testutils.MockProductItemRepository)
	products.On("GetByBranchID", ctx, branch, entity.ProductKind(""), "BC-001", 50, 0).Return([]*entity.Product{}, nil)
	items.On("GetByBarcode", ctx, "BC-001").Return(piece, nil)

	got, err := NewService(products, items, nil, nil).ListProducts(ctx, ListProductsInput{BranchID: branch, Search: "BC-001"})

	assert.NoError(t, err)
	assert.Empty(t, got)
	products.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
}

func TestListProductsLoadsEveryProductsItemsInOneQuery(t *testing.T) {
	ctx := context.Background()
	branch := primitive.NewObjectID()
	a := &entity.Product{ID: primitive.NewObjectID(), BranchID: branch, IsActive: true}
	b := &entity.Product{ID: primitive.NewObjectID(), BranchID: branch, IsActive: true}
	products, items := new(testutils.MockProductRepository), new(testutils.MockProductItemRepository)
	products.On("GetByBranchID", ctx, branch, entity.ProductKind(""), "", 50, 0).Return([]*entity.Product{a, b}, nil)
	items.On("GetByProductIDs", ctx, []primitive.ObjectID{a.ID, b.ID}, available).Return([]*entity.ProductItem{
		{ProductID: b.ID, Barcode: "B1"}, {ProductID: a.ID, Barcode: "A1"}, {ProductID: b.ID, Barcode: "B2"},
	}, nil)

	got, err := NewService(products, items, nil, nil).ListProducts(ctx, ListProductsInput{BranchID: branch})

	assert.NoError(t, err)
	assert.Len(t, got[0].Items, 1)
	assert.Len(t, got[1].Items, 2)
	items.AssertNotCalled(t, "GetByProductID", mock.Anything, mock.Anything, mock.Anything)
}

func TestListProductsDoesNotOfferASoldPieceByItsBarcode(t *testing.T) {
	ctx := context.Background()
	branch := primitive.NewObjectID()
	sold := &entity.ProductItem{ID: primitive.NewObjectID(), ProductID: primitive.NewObjectID(), BranchID: branch, Barcode: "BC-001", Status: entity.ProductStatusSold}
	products, items := new(testutils.MockProductRepository), new(testutils.MockProductItemRepository)
	products.On("GetByBranchID", ctx, branch, entity.ProductKind(""), "BC-001", 50, 0).Return([]*entity.Product{}, nil)
	items.On("GetByBarcode", ctx, "BC-001").Return(sold, nil)

	got, err := NewService(products, items, nil, nil).ListProducts(ctx, ListProductsInput{BranchID: branch, Search: "BC-001"})

	assert.NoError(t, err)
	assert.Empty(t, got)
	products.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
}

func TestListProductsShowsAScannedPieceOnlyOnTheFirstPage(t *testing.T) {
	ctx := context.Background()
	branch := primitive.NewObjectID()
	ring := &entity.Product{ID: primitive.NewObjectID(), BranchID: branch, IsActive: true}
	piece := &entity.ProductItem{ProductID: ring.ID, BranchID: branch, Barcode: "R12", Status: entity.ProductStatusAvailable}
	products, items := new(testutils.MockProductRepository), new(testutils.MockProductItemRepository)
	products.On("GetByID", ctx, ring.ID).Return(ring, nil)
	items.On("GetByBarcode", ctx, "R12").Return(piece, nil)

	got, err := NewService(products, items, nil, nil).ListProducts(ctx, ListProductsInput{BranchID: branch, Search: "R12", Offset: 20})

	assert.NoError(t, err)
	assert.Empty(t, got)
	products.AssertNotCalled(t, "GetByBranchID", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
