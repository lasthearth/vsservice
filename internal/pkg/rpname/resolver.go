// Package rpname reads the role-play names the game stores on player profiles.
package rpname

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const collectionName = "verification_requests"

// Resolver joins role-play names onto records that store only player IDs and
// game names. It never writes to the player profile.
type Resolver struct {
	coll *mongo.Collection
}

// New binds the resolver to the player-profile collection of db.
func New(db *mongo.Database) *Resolver {
	return &Resolver{coll: db.Collection(collectionName)}
}

// Resolve returns the RP names for userIDs in one collection read. A player
// without a verification request, or without an RP name, has no error and an
// empty name in the result.
func (r *Resolver) Resolve(ctx context.Context, userIDs []string) (map[string]string, error) {
	filter, projection := buildQuery(userIDs)
	if filter == nil {
		return map[string]string{}, nil
	}

	cursor, err := r.coll.Find(ctx, filter, options.Find().SetProjection(projection))
	if err != nil {
		return nil, fmt.Errorf("find role-play names: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	var rows []struct {
		UserID string `bson:"user_id"`
		RPName string `bson:"user_rp_name"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode role-play names: %w", err)
	}

	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.UserID] = row.RPName
	}
	return names, nil
}

// buildQuery keeps the batch contract testable without a MongoDB server. Empty
// IDs cannot join a player, and de-duplication keeps a long purchase history
// from sending the same profile key to MongoDB repeatedly.
func buildQuery(userIDs []string) (bson.D, bson.D) {
	seen := make(map[string]struct{}, len(userIDs))
	ids := make(bson.A, 0, len(userIDs))
	for _, id := range userIDs {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, nil
	}

	return bson.D{
			{Key: "user_id", Value: bson.D{{Key: "$in", Value: ids}}},
		}, bson.D{
			{Key: "user_id", Value: 1},
			{Key: "user_rp_name", Value: 1},
		}
}
