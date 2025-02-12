package repository

import "go-note/internal/domain/entity"

// NoteRepository defines the interface for note data operations
type NoteRepository interface {
	Create(note *entity.Note) error
	FindByID(id string) (*entity.Note, error)
	FindByUserID(userID string, isArchived *bool) ([]*entity.Note, error)
	Update(note *entity.Note) error
	Delete(id string) error
}

