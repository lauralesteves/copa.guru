//go:generate mockgen -source=leaderboard_repository.go -destination=leaderboard_repository_mock.go -package=repositories

package repositories

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type LeaderboardRepository interface {
	List(limit, offset int64) ([]*models.LeaderboardEntry, int64, error)
	GetByUserID(userID bson.ObjectID) (*models.LeaderboardEntry, error)
	ReplaceAll(entries []*models.LeaderboardEntry) error
	Count() (int64, error)
}

type leaderboardRepository struct {
	collection *mongo.Collection
}

func NewLeaderboardRepository(db *config.MongoContext) LeaderboardRepository {
	collection := db.Client.Database(db.Database.Name()).Collection(config.LeaderboardCollection)
	return &leaderboardRepository{collection: collection}
}

// List returns a paginated slice of leaderboard entries sorted by rank ascending,
// along with the total count of entries in the collection.
func (r *leaderboardRepository) List(limit, offset int64) ([]*models.LeaderboardEntry, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	total, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "rank", Value: 1}}).
		SetSkip(offset).
		SetLimit(limit)

	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var entries []*models.LeaderboardEntry
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}

// GetByUserID returns a single leaderboard entry for the given user.
// Returns nil if the user has no entry in the leaderboard.
func (r *leaderboardRepository) GetByUserID(userID bson.ObjectID) (*models.LeaderboardEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var entry models.LeaderboardEntry
	err := r.collection.FindOne(ctx, bson.M{"userId": userID}).Decode(&entry)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &entry, nil
}

// ReplaceAll replaces the whole leaderboard with the given entries. If entries is
// empty, it only drops the collection.
//
// The entries and their indexes are written to a staging collection, which is
// then renamed over the leaderboard. The rename is atomic, so readers never get
// an empty or partial ranking (a read in flight during the swap may fail with
// QueryPlanKilled) and a failed run keeps the previous one. Each call
// has its own staging collection, so concurrent rebuilds (two matches finishing
// together, a retry, the daily schedule) never mix entries: the last one wins.
func (r *leaderboardRepository) ReplaceAll(entries []*models.LeaderboardEntry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if len(entries) == 0 {
		return r.collection.Drop(ctx)
	}

	now := time.Now()
	docs := make([]interface{}, len(entries))
	for i, e := range entries {
		e.CreatedAt = now
		e.UpdatedAt = now
		docs[i] = e
	}

	staging := r.collection.Database().Collection(r.collection.Name() + "_staging_" + bson.NewObjectID().Hex())
	if err := r.publish(ctx, staging, docs); err != nil {
		// ctx may have expired, so the cleanup has its own deadline.
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer dropCancel()
		if dropErr := staging.Drop(dropCtx); dropErr != nil {
			slog.Warn("failed to drop leaderboard staging collection", "collection", staging.Name(), "error", dropErr)
		}
		return err
	}
	return nil
}

// publish fills staging with docs and renames it over the leaderboard.
func (r *leaderboardRepository) publish(ctx context.Context, staging *mongo.Collection, docs []interface{}) error {
	if _, err := staging.InsertMany(ctx, docs); err != nil {
		return err
	}
	if err := ensureLeaderboardIndexes(ctx, staging); err != nil {
		return err
	}

	dbName := r.collection.Database().Name()
	return r.collection.Database().Client().Database("admin").RunCommand(ctx, bson.D{
		{Key: "renameCollection", Value: dbName + "." + staging.Name()},
		{Key: "to", Value: dbName + "." + r.collection.Name()},
		{Key: "dropTarget", Value: true},
	}).Err()
}

// Count returns the total number of entries in the leaderboard.
func (r *leaderboardRepository) Count() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return r.collection.CountDocuments(ctx, bson.M{})
}

// ensureLeaderboardIndexes creates indexes for userId (unique), scoring tiebreakers
// (totalPoints desc + exactScores desc), and rank ordering.
func ensureLeaderboardIndexes(ctx context.Context, collection *mongo.Collection) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "userId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "totalPoints", Value: -1},
				{Key: "exactScores", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "rank", Value: 1}},
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	return err
}
