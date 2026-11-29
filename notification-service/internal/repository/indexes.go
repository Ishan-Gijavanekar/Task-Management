package repository

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *Mongorepository) EnsureIndexes(
	ctx context.Context,
) error {

	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "createdAt", Value: -1},
				{Key: "_id", Value: -1},
			},

			Options: options.Index().
				SetName("idx_user_created_id"),
		},

		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "readAt", Value: 1},
				{Key: "createdAt", Value: -1},
				{Key: "_id", Value: -1},
			},

			Options: options.Index().
				SetName("idx_user_read_created_id"),
		},

		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "workspaceId", Value: 1},
				{Key: "createdAt", Value: -1},
				{Key: "_id", Value: -1},
			},

			Options: options.Index().
				SetName("idx_user_workspace_created_id"),
		},

		{
			Keys: bson.D{
				{Key: "sourceKey", Value: 1},
				{Key: "userId", Value: 1},
				{Key: "type", Value: 1},
			},

			Options: options.Index().
				SetName("uq_source_user_type").
				SetUnique(true),
		},
	}

	_, err := r.notifications.Indexes().CreateMany(
		ctx,
		indexes,
	)

	if err != nil {
		return fmt.Errorf(
			"create notification indexes: %w",
			err,
		)
	}

	// Create the preferences collection if it does not
	// already exist. MongoDB creates its _id index.
	err = r.preferances.Database().CreateCollection(
		ctx,
		PreferancesCollection,
	)

	if err != nil {
		var commandErr mongo.CommandError

		// MongoDB error 48: NamespaceExists.
		if !isNamespaceExists(err, &commandErr) {
			return fmt.Errorf(
				"create preferences collection: %w",
				err,
			)
		}
	}

	return nil
}

func isNamespaceExists(
	err error,
	commandErr *mongo.CommandError,
) bool {

	return errors.As(err, commandErr) &&
		commandErr.Code == 48
}
