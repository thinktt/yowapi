package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/thinktt/yowapi/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type moveTelemetry struct {
	GameID        string    `bson:"gameId"`
	Index         int       `bson:"index"`
	Type          string    `bson:"type"`
	Platform      string    `bson:"platform,omitempty"`
	Engine        string    `bson:"engine,omitempty"`
	EngineVersion string    `bson:"engineVersion,omitempty"`
	BookName      string    `bson:"bookName,omitempty"`
	RealTime      *int32    `bson:"realTime,omitempty"`
	WorkTime      *int      `bson:"workTime,omitempty"`
	SearchID      *int      `bson:"searchId,omitempty"`
	Warning       *string   `bson:"warning,omitempty"`
	RecordedAt    time.Time `bson:"recordedAt"`
}

var moveTelemetryIndex struct {
	sync.Mutex
	isReady bool
}

func AddMoveTelemetry(moveResponse models.MoveData) error {
	// Bound telemetry work so a storage failure doesn't hold up the response queue
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	collection := client.Database("yow_telemetry").Collection("moves")

	// Keep retries from creating more than one telemetry record per move
	err := ensureMoveTelemetryIndex(ctx, collection)
	if err != nil {
		return fmt.Errorf("could not create the unique (gameId, index) index on yow_telemetry.moves: %w", err)
	}

	record := moveTelemetry{
		GameID:        moveResponse.GameId,
		Index:         moveResponse.Index,
		Type:          moveResponse.Type,
		Platform:      moveResponse.Platform,
		Engine:        moveResponse.Engine,
		EngineVersion: moveResponse.EngineVersion,
		BookName:      moveResponse.BookName,
		WorkTime:      moveResponse.WorkTime,
		SearchID:      moveResponse.SearchID,
		Warning:       moveResponse.Warning,
		RecordedAt:    time.Now(),
	}
	if moveResponse.RealTime != nil {
		realTime := int32(*moveResponse.RealTime)
		record.RealTime = &realTime
	}

	// Game ID and move index identify the same move on each retry
	filter := bson.M{"gameId": record.GameID, "index": record.Index}

	// Only fill in the record on insert so retries preserve recordedAt
	update := bson.M{"$setOnInsert": record}
	_, err = collection.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		// Another API instance inserted the same move while this upsert was running
		return nil
	}
	return err
}

func ensureMoveTelemetryIndex(ctx context.Context, collection *mongo.Collection) error {
	moveTelemetryIndex.Lock()
	defer moveTelemetryIndex.Unlock()

	if moveTelemetryIndex.isReady {
		return nil
	}

	index := mongo.IndexModel{
		Keys:    bson.D{{Key: "gameId", Value: 1}, {Key: "index", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err := collection.Indexes().CreateOne(ctx, index)
	if err != nil {
		return err
	}
	moveTelemetryIndex.isReady = true
	return nil
}
