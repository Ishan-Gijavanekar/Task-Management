package domain

import "time"

type ProcessedEvent struct {
	ID             string    `bson:"_id"`
	EventID        string    `bson:"eventId"`
	Type           string    `bson:"type"`
	Outcome        string    `bson:"outcome"`
	CreatedCount   int       `bson:"createdCount"`
	DuplicateCount int       `bson:"duplicateCount"`
	SkippedCount   int       `bson:"skippedCount"`
	ProcessedAt    time.Time `bson:"processedAt"`
}
