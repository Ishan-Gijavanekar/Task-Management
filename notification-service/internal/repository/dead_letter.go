package repository

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DeadLetterRepository interface {
	Quarantine(context.Context, string, string, uint64, string, []byte, string, time.Time) error
}

func (r *Mongorepository) Quarantine(ctx context.Context, consumer, stream string, sequence uint64, subject string, payload []byte, errorCode string, now time.Time) error {
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	id := fmt.Sprintf("%s:%s:%d", consumer, stream, sequence)
	_, err := r.deadLetters.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$setOnInsert": bson.M{"consumer": consumer, "stream": stream, "streamSequence": sequence, "subject": subject, "payloadHash": hash, "errorCode": errorCode, "createdAt": now, "status": "open"}}, options.Update().SetUpsert(true))
	if err != nil {
		return fmt.Errorf("quarantine event: %w", err)
	}
	return nil
}
