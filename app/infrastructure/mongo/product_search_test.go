package mongo

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestProductSearchMatchesTheTextLiterally(t *testing.T) {
	filter := productListFilter(primitive.NewObjectID(), "", "แหวน (1g)")

	or := filter["$or"].([]bson.M)
	if got := or[0]["name"].(bson.M)["$regex"]; got != `แหวน \(1g\)` {
		t.Fatalf("expected the brackets escaped, got %q", got)
	}
}
