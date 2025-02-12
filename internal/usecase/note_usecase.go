package usecase

import (
	"errors"

	"go-note/internal/domain/entity"
	"go-note/internal/domain/repository"
)

// NoteUsecase defines the interface for note use cases
type NoteUsecase interface {
	CreateNote(userID, title, content string) (*entity.Note, error)
	GetNoteByID(noteID, userID string) (*entity.Note, error)
	ListNotesByUser(userID string, isArchived *bool) ([]*entity.Note, error)
	UpdateNote(noteID, userID, title, content string) (*entity.Note, error)
	ArchiveNote(noteID, userID string) error
	UnarchiveNote(noteID, userID string) error
	DeleteNote(noteID, userID string) error
}

type noteUsecase struct {
	noteRepo repository.NoteRepository
}

// NewNoteUsecase creates a new note use case
func NewNoteUsecase(noteRepo repository.NoteRepository) NoteUsecase {
	return &noteUsecase{
		noteRepo: noteRepo,
	}
}

func (u *noteUsecase) CreateNote(userID, title, content string) (*entity.Note, error) {
	note := &entity.Note{
		UserID:     userID,
		Title:      title,
		Content:    content,
		IsArchived: false,
	}

	if err := u.noteRepo.Create(note); err != nil {
		return nil, err
	}

	return note, nil
}

func (u *noteUsecase) GetNoteByID(noteID, userID string) (*entity.Note, error) {
	note, err := u.noteRepo.FindByID(noteID)
	if err != nil {
		return nil, err
	}

	// Verify note belongs to user
	if note.UserID != userID {
		return nil, errors.New("note not found")
	}

	return note, nil
}

func (u *noteUsecase) ListNotesByUser(userID string, isArchived *bool) ([]*entity.Note, error) {
	return u.noteRepo.FindByUserID(userID, isArchived)
}

func (u *noteUsecase) UpdateNote(noteID, userID, title, content string) (*entity.Note, error) {
	// Get existing note
	note, err := u.noteRepo.FindByID(noteID)
	if err != nil {
		return nil, err
	}

	// Verify note belongs to user
	if note.UserID != userID {
		return nil, errors.New("note not found")
	}

	// Update note
	note.Title = title
	note.Content = content

	if err := u.noteRepo.Update(note); err != nil {
		return nil, err
	}

	return note, nil
}

func (u *noteUsecase) ArchiveNote(noteID, userID string) error {
	note, err := u.noteRepo.FindByID(noteID)
	if err != nil {
		return err
	}

	if note.UserID != userID {
		return errors.New("note not found")
	}

	note.IsArchived = true
	return u.noteRepo.Update(note)
}

func (u *noteUsecase) UnarchiveNote(noteID, userID string) error {
	note, err := u.noteRepo.FindByID(noteID)
	if err != nil {
		return err
	}

	if note.UserID != userID {
		return errors.New("note not found")
	}

	note.IsArchived = false
	return u.noteRepo.Update(note)
}

func (u *noteUsecase) DeleteNote(noteID, userID string) error {
	note, err := u.noteRepo.FindByID(noteID)
	if err != nil {
		return err
	}

	if note.UserID != userID {
		return errors.New("note not found")
	}

	return u.noteRepo.Delete(noteID)
}

