package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func setupMongoTest(
	t *testing.T,
) *Mongorepository {

	t.Helper()

	uri := os.Getenv("MONGO_INTEGRATION_URI")

	if uri == "" {
		t.Skip("MONGO_INTEGRATION_URI is not configured")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	client, err := mongo.Connect(
		ctx,
		options.Client().ApplyURI(uri),
	)

	if err != nil {
		t.Fatal(err)
	}

	dbName := "notification_test_" +
		primitive.NewObjectID().Hex()

	db := client.Database(dbName)

	t.Cleanup(func() {
		cleanupCtx, done := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer done()

		if err := db.Drop(cleanupCtx); err != nil {
			t.Errorf("drop test database: %v", err)
		}

		if err := client.Disconnect(cleanupCtx); err != nil {
			t.Errorf("disconnect mongodb: %v", err)
		}
	})

	if err := client.Ping(ctx, nil); err != nil {
		t.Fatal(err)
	}

	repo := NewMongoRepository(db)

	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}

	return repo
}

func testNotification(
	userID string,
	sourceKey string,
) *domain.Notification {

	return &domain.Notification{
		ID: primitive.NewObjectID(),

		UserID: userID,

		SourceKey: sourceKey,

		Type: domain.NotificationSystem,

		Title: "Test notification",

		Message: "Integration test notification.",

		Priority: domain.Medium,

		CreatedAt: time.Now().
			UTC().
			Truncate(time.Millisecond),
	}
}

func TestMongoCreateIdempotency(t *testing.T) {
	repo := setupMongoTest(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	first, created, err := repo.Create(
		ctx,
		testNotification(
			"user-001",
			"event:001",
		),
	)

	if err != nil || !created {
		t.Fatalf(
			"first creation failed: %v",
			err,
		)
	}

	second, created, err := repo.Create(
		ctx,
		testNotification(
			"user-001",
			"event:001",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	if created {
		t.Fatal("duplicate notification was created")
	}

	if first.ID != second.ID {
		t.Fatal("expected the existing notification")
	}

	count, err := repo.CountUnread(
		ctx,
		"user-001",
	)

	if err != nil || count != 1 {
		t.Fatalf(
			"expected one notification, count=%d err=%v",
			count,
			err,
		)
	}
}

func TestMongoMarkRead(t *testing.T) {
	repo := setupMongoTest(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	notification, _, err := repo.Create(
		ctx,
		testNotification(
			"user-001",
			"event:002",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	firstReadAt := time.Now().
		UTC().
		Truncate(time.Millisecond)

	err = repo.MarkRead(
		ctx,
		"user-002",
		notification.ID,
		firstReadAt,
	)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("another user must not update notification")
	}

	err = repo.MarkRead(
		ctx,
		"user-001",
		notification.ID,
		firstReadAt,
	)

	if err != nil {
		t.Fatal(err)
	}

	err = repo.MarkRead(
		ctx,
		"user-001",
		notification.ID,
		firstReadAt.Add(time.Hour),
	)

	if err != nil {
		t.Fatal(err)
	}

	stored, err := repo.GetByID(
		ctx,
		"user-001",
		notification.ID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if stored.ReadAt == nil ||
		!stored.ReadAt.Equal(firstReadAt) {

		t.Fatal("original read timestamp was modified")
	}

	count, err := repo.CountUnread(
		ctx,
		"user-001",
	)

	if err != nil || count != 0 {
		t.Fatal("expected zero unread notifications")
	}
}

func TestMongoNotificationPagination(t *testing.T) {
	repo := setupMongoTest(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	// Deliberately use identical timestamps to verify
	// that _id acts as a deterministic tie-breaker.
	createdAt := time.Now().
		UTC().
		Truncate(time.Millisecond)

	for _, sourceKey := range []string{
		"event:001",
		"event:002",
		"event:003",
		"event:004",
		"event:005",
	} {

		notification := testNotification(
			"user-001",
			sourceKey,
		)

		notification.CreatedAt = createdAt

		if _, _, err := repo.Create(
			ctx,
			notification,
		); err != nil {

			t.Fatal(err)
		}
	}

	seen := make(map[primitive.ObjectID]bool)

	cursor := ""

	for pageNumber := 0; pageNumber < 3; pageNumber++ {

		page, err := repo.List(
			ctx,
			domain.NotificationFIlter{
				UserID: "user-001",
				Limit:  2,
				Cursor: cursor,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		for _, notification := range page.Notification {
			if seen[notification.ID] {
				t.Fatal("duplicate item across pages")
			}

			seen[notification.ID] = true
		}

		if pageNumber < 2 {
			if !page.HasMore || page.NextCursor == "" {
				t.Fatal("expected another page")
			}
		} else {
			if page.HasMore || page.NextCursor != "" {
				t.Fatal("unexpected additional page")
			}
		}

		cursor = page.NextCursor
	}

	if len(seen) != 5 {
		t.Fatalf(
			"expected five notifications, got %d",
			len(seen),
		)
	}
}

func TestMongoUpdatePreferences(t *testing.T) {
	repo := setupMongoTest(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	disabled := false

	enabled := true

	first, err := repo.UpdatePreferances(
		ctx,
		"user-001",
		domain.UpdatePreferanceInput{
			Mentions: &disabled,
		},
		time.Now().UTC(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if first.Mentions ||
		!first.TaskUpdates ||
		first.EmailEnabled {

		t.Fatal("incorrect initial preference values")
	}

	second, err := repo.UpdatePreferances(
		ctx,
		"user-001",
		domain.UpdatePreferanceInput{
			EmailEnabled: &enabled,
		},
		time.Now().UTC(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if second.Mentions ||
		!second.TaskUpdates ||
		!second.EmailEnabled {

		t.Fatal("unrelated preferences were overwritten")
	}
}

func TestMongoMarkAllRead(t *testing.T) {
	repo := setupMongoTest(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	for _, userID := range []string{
		"user-001",
		"user-002",
	} {

		for _, sourceKey := range []string{
			"event:001",
			"event:002",
		} {

			_, _, err := repo.Create(
				ctx,
				testNotification(
					userID,
					sourceKey,
				),
			)

			if err != nil {
				t.Fatal(err)
			}
		}
	}

	modified, err := repo.MarkAllRead(
		ctx,
		"user-001",
		time.Now().UTC(),
	)

	if err != nil || modified != 2 {
		t.Fatalf(
			"expected two modified records, got %d: %v",
			modified,
			err,
		)
	}

	count, err := repo.CountUnread(
		ctx,
		"user-001",
	)

	if err != nil || count != 0 {
		t.Fatal("user-001 must have zero unread notifications")
	}

	count, err = repo.CountUnread(
		ctx,
		"user-002",
	)

	if err != nil || count != 2 {
		t.Fatal("user-002 notifications must remain unread")
	}
}
