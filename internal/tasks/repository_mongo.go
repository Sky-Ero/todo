package tasks

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type mongoNoteRepository struct {
	coll *mongo.Collection
}

func NewNoteRepository(db *mongo.Database) *mongoNoteRepository {
	return &mongoNoteRepository{
		coll: db.Collection("task_notes"),
	}
}

func (r *mongoNoteRepository) Create(ctx context.Context, note Note) (Note, error) {
	note.ID = bson.NewObjectID().Hex()
	note.CreatedAt = time.Now()

	_, err := r.coll.InsertOne(ctx, note)
	if err != nil {
		return Note{}, err
	}

	return note, nil
}

func (r *mongoNoteRepository) GetByTaskID(ctx context.Context, taskID int64) ([]Note, error) {

	filter := bson.M{"task_id": taskID}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.WithoutCancel(ctx))

	notes := make([]Note, 0)

	if err := cursor.All(ctx, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *mongoNoteRepository) DeleteByTaskID(ctx context.Context, taskID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"task_id": taskID})
	return err
}

func (r *mongoNoteRepository) GetByID(ctx context.Context, noteID string) (Note, error) {
	var note Note
	err := r.coll.FindOne(ctx, bson.M{"_id": noteID}).Decode(&note)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Note{}, ErrNoteNotFound
	}
	if err != nil {
		return Note{}, err
	}
	return note, nil
}

func (r *mongoNoteRepository) DeleteByID(ctx context.Context, noteID string) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": noteID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNoteNotFound
	}
	return nil
}
