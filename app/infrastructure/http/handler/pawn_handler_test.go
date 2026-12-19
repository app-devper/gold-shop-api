package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devper-gold/gold-shop-api/app/domain/entity"
	"github.com/devper-gold/gold-shop-api/app/feature/pawn"
	"github.com/devper-gold/gold-shop-api/app/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func redeem(t *testing.T, body string) (*httptest.ResponseRecorder, *testutils.MockPawnRepository) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	id := primitive.NewObjectID()
	pawns := new(testutils.MockPawnRepository)
	pawns.On("GetByID", mock.Anything, id).Return(&entity.Pawn{ID: id, Status: entity.PawnStatusActive, Principal: 10000}, nil)
	pawns.On("Update", mock.Anything, mock.Anything).Return(nil)
	h := NewPawnHandler(pawn.NewService(pawns, new(testutils.MockBranchRepository), new(testutils.MockCustomerRepository)))

	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/pawns/"+id.Hex()+"/redeem", strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: id.Hex()}}
	h.Redeem(ctx)
	return w, pawns
}

func TestRedeemAcceptsZeroInterest(t *testing.T) {
	w, pawns := redeem(t, `{"interest":0,"discount":0}`)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	pawns.AssertCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestRedeemStillNeedsTheInterestField(t *testing.T) {
	w, pawns := redeem(t, `{"discount":0}`)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	pawns.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}
