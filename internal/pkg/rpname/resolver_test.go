package rpname

import (
	"context"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestBuildQueryDeduplicatesAndProjectsOnlyRPNames(t *testing.T) {
	filter, projection := buildQuery([]string{"p1", "", "p2", "p1", "p2", ""})

	wantFilter := bson.D{
		{Key: "user_id", Value: bson.D{{Key: "$in", Value: bson.A{"p1", "p2"}}}},
	}
	if !reflect.DeepEqual(filter, wantFilter) {
		t.Fatalf("filter = %#v, want %#v", filter, wantFilter)
	}

	wantProjection := bson.D{
		{Key: "user_id", Value: 1},
		{Key: "user_rp_name", Value: 1},
	}
	if !reflect.DeepEqual(projection, wantProjection) {
		t.Fatalf("projection = %#v, want %#v", projection, wantProjection)
	}
}

func TestBuildQuerySkipsAnEmptyBatch(t *testing.T) {
	filter, projection := buildQuery([]string{"", ""})
	if filter != nil || projection != nil {
		t.Fatalf("empty IDs built a query: filter=%v projection=%v", filter, projection)
	}

	// A nil collection makes an accidental Find call panic here: an empty batch
	// must return before it touches MongoDB.
	names, err := (&Resolver{}).Resolve(context.Background(), []string{"", ""})
	if err != nil {
		t.Fatalf("Resolve empty batch: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("Resolve empty batch = %v, want no names", names)
	}
}
