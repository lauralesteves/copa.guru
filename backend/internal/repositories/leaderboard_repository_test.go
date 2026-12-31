package repositories

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func sampleEntries() []*models.LeaderboardEntry {
	return []*models.LeaderboardEntry{
		{UserID: bson.NewObjectID(), UserName: "Alice", TotalPoints: 30, ExactScores: 2, CorrectResults: 2, TotalPredictions: 5, Rank: 1},
		{UserID: bson.NewObjectID(), UserName: "Bob", TotalPoints: 20, ExactScores: 1, CorrectResults: 2, TotalPredictions: 5, Rank: 2},
		{UserID: bson.NewObjectID(), UserName: "Carol", TotalPoints: 10, ExactScores: 0, CorrectResults: 2, TotalPredictions: 5, Rank: 3},
	}
}

// --- List ---

func TestList(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	entries := sampleEntries()
	if err := repo.ReplaceAll(entries); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	results, total, err := repo.List(10, 0)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
	if len(results) != 3 {
		t.Errorf("len(results) = %d, want 3", len(results))
	}
	if results[0].Rank != 1 {
		t.Errorf("first result rank = %d, want 1", results[0].Rank)
	}
}

func TestList_Pagination(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	if err := repo.ReplaceAll(sampleEntries()); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	results, total, err := repo.List(2, 0)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
	if len(results) != 2 {
		t.Errorf("len(results) = %d, want 2", len(results))
	}

	results, _, err = repo.List(2, 2)
	if err != nil {
		t.Fatalf("List() offset error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("len(results) = %d, want 1", len(results))
	}
}

func TestList_Empty(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)

	results, total, err := repo.List(10, 0)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if total != 0 {
		t.Errorf("total = %d, want 0", total)
	}
	if len(results) != 0 {
		t.Errorf("len(results) = %d, want 0", len(results))
	}
}

// --- GetByUserID ---

func TestGetByUserID(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	entries := sampleEntries()
	if err := repo.ReplaceAll(entries); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	found, err := repo.GetByUserID(entries[1].UserID)
	if err != nil {
		t.Fatalf("GetByUserID() error: %v", err)
	}
	if found == nil {
		t.Fatal("expected entry, got nil")
	}
	if found.UserName != "Bob" {
		t.Errorf("UserName = %q, want %q", found.UserName, "Bob")
	}
	if found.Rank != 2 {
		t.Errorf("Rank = %d, want 2", found.Rank)
	}
}

func TestGetByUserID_NotFound(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)

	found, err := repo.GetByUserID(bson.NewObjectID())
	if err != nil {
		t.Fatalf("GetByUserID() error: %v", err)
	}
	if found != nil {
		t.Error("expected nil for nonexistent user")
	}
}

// --- ReplaceAll ---

func TestReplaceAll(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)

	first := sampleEntries()
	if err := repo.ReplaceAll(first); err != nil {
		t.Fatalf("first ReplaceAll() error: %v", err)
	}

	count, _ := repo.Count()
	if count != 3 {
		t.Errorf("count after first replace = %d, want 3", count)
	}

	second := []*models.LeaderboardEntry{
		{UserID: bson.NewObjectID(), UserName: "Dave", TotalPoints: 50, Rank: 1},
		{UserID: bson.NewObjectID(), UserName: "Eve", TotalPoints: 40, Rank: 2},
	}
	if err := repo.ReplaceAll(second); err != nil {
		t.Fatalf("second ReplaceAll() error: %v", err)
	}

	count, _ = repo.Count()
	if count != 2 {
		t.Errorf("count after second replace = %d, want 2", count)
	}

	results, _, _ := repo.List(10, 0)
	if results[0].UserName != "Dave" {
		t.Errorf("first entry = %q, want Dave", results[0].UserName)
	}
}

func TestReplaceAll_Empty(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)

	if err := repo.ReplaceAll(sampleEntries()); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	if err := repo.ReplaceAll([]*models.LeaderboardEntry{}); err != nil {
		t.Fatalf("ReplaceAll(empty) error: %v", err)
	}

	count, _ := repo.Count()
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestReplaceAll_SetsUpdatedAt(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	entries := []*models.LeaderboardEntry{
		{UserID: bson.NewObjectID(), UserName: "Test", TotalPoints: 10, Rank: 1},
	}

	before := time.Now().Add(-1 * time.Second)
	if err := repo.ReplaceAll(entries); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	results, _, _ := repo.List(1, 0)
	if results[0].UpdatedAt.Before(before) {
		t.Error("expected UpdatedAt to be set")
	}
}

func TestReplaceAll_FailureKeepsPreviousRanking(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	if err := repo.ReplaceAll(sampleEntries()); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	// The same user twice violates the unique index.
	userID := bson.NewObjectID()
	err := repo.ReplaceAll([]*models.LeaderboardEntry{{UserID: userID, Rank: 1}, {UserID: userID, Rank: 2}})
	if err == nil {
		t.Fatal("expected an error for a duplicated user")
	}

	if count, err := repo.Count(); err != nil || count != 3 {
		t.Errorf("Count() = %d, %v, want the previous 3 entries", count, err)
	}
	assertNoStagingCollections(t, mc)
}

func TestReplaceAll_Concurrent(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)
	base := sampleEntries()
	if err := repo.ReplaceAll(base); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	var writers sync.WaitGroup
	for range 4 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for range 2 {
				entries := make([]*models.LeaderboardEntry, len(base))
				for i, e := range base {
					entries[i] = &models.LeaderboardEntry{UserID: e.UserID, UserName: e.UserName, Rank: e.Rank}
				}
				if err := repo.ReplaceAll(entries); err != nil {
					t.Errorf("concurrent ReplaceAll() error: %v", err)
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		writers.Wait()
		close(done)
	}()

	// Readers must see a complete ranking at any moment. A read in flight at the
	// very instant of the swap may be killed by the server, but never returns
	// partial data.
	const queryPlanKilled = 175
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		count, err := repo.Count()
		var serverErr mongo.ServerError
		if errors.As(err, &serverErr) && serverErr.HasErrorCode(queryPlanKilled) {
			continue
		}
		if err != nil || count != int64(len(base)) {
			t.Errorf("Count() during rebuilds = %d, %v, want %d", count, err, len(base))
			break
		}
		time.Sleep(time.Millisecond)
	}
	<-done

	assertNoStagingCollections(t, mc)

	// _id, userId, totalPoints+exactScores and rank.
	specs, err := mc.Database.Collection(config.LeaderboardCollection).Indexes().ListSpecifications(context.Background())
	if err != nil {
		t.Fatalf("list indexes: %v", err)
	}
	if len(specs) != 4 {
		t.Errorf("len(indexes) = %d, want 4", len(specs))
	}
}

func assertNoStagingCollections(t *testing.T, mc *config.MongoContext) {
	t.Helper()
	names, err := mc.Database.ListCollectionNames(context.Background(), bson.M{})
	if err != nil {
		t.Fatalf("list collections: %v", err)
	}
	for _, name := range names {
		if strings.HasPrefix(name, config.LeaderboardCollection+"_staging_") {
			t.Errorf("staging collection %s was left behind", name)
		}
	}
}

// --- Count ---

func TestCount(t *testing.T) {
	mc, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewLeaderboardRepository(mc)

	count, err := repo.Count()
	if err != nil {
		t.Fatalf("Count() error: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}

	if err := repo.ReplaceAll(sampleEntries()); err != nil {
		t.Fatalf("ReplaceAll() error: %v", err)
	}

	count, err = repo.Count()
	if err != nil {
		t.Fatalf("Count() error: %v", err)
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
}
