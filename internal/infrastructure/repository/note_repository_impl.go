package repository

import (
	"context"
	"errors"
	"time"

	"go-note/internal/domain/entity"
	"go-note/internal/domain/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type noteRepository struct {
	collection *mongo.Collection
}

// NewNoteRepository creates a new note repository implementation
func NewNoteRepository(db *mongo.Database) repository.NoteRepository {
	return &noteRepository{
		collection: db.Collection("notes"),
	}
}

func (r *noteRepository) Create(note *entity.Note) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	note.CreatedAt = time.Now()
	note.UpdatedAt = time.Now()

	result, err := r.collection.InsertOne(ctx, note)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		note.ID = oid.Hex()
	}

	return nil
}

func (r *noteRepository) FindByID(id string) (*entity.Note, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid note ID")
	}

	var note entity.Note
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&note)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("note not found")
		}
		return nil, err
	}

	return &note, nil
}

func (r *noteRepository) FindByUserID(userID string, isArchived *bool) ([]*entity.Note, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"user_id": userID}
	if isArchived != nil {
		filter["is_archived"] = *isArchived
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notes []*entity.Note
	if err := cursor.All(ctx, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *noteRepository) Update(note *entity.Note) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(note.ID)
	if err != nil {
		return errors.New("invalid note ID")
	}

	note.UpdatedAt = time.Now()

	update := bson.M{
		"$set": bson.M{
			"title":       note.Title,
			"content":     note.Content,
			"is_archived": note.IsArchived,
			"updated_at":  note.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("note not found")
	}

	return nil
}

func (r *noteRepository) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid note ID")
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("note not found")
	}

	return nil
}

