package handler

import (
	"net/http"
	"strconv"

	"go-note/internal/delivery/http/dto"
	"go-note/internal/delivery/http/util"
	"go-note/internal/usecase"

	"github.com/labstack/echo/v4"
)

type NoteHandler struct {
	noteUsecase usecase.NoteUsecase
}

// NewNoteHandler creates a new note handler
func NewNoteHandler(noteUsecase usecase.NoteUsecase) *NoteHandler {
	return &NoteHandler{
		noteUsecase: noteUsecase,
	}
}

// CreateNote handles note creation
func (h *NoteHandler) CreateNote(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.CreateNoteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	note, err := h.noteUsecase.CreateNote(userID, req.Title, req.Content)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return util.SuccessResponseCreated(c, note)
}

// GetNoteByID handles getting a note by ID
func (h *NoteHandler) GetNoteByID(c echo.Context) error {
	userID := c.Get("user_id").(string)
	noteID := c.Param("id")

	note, err := h.noteUsecase.GetNoteByID(noteID, userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return util.SuccessResponseOK(c, note)
}

// ListNotes handles listing notes for a user
func (h *NoteHandler) ListNotes(c echo.Context) error {
	userID := c.Get("user_id").(string)

	// Get optional is_archived filter from query parameter
	var isArchived *bool
	if archivedParam := c.QueryParam("archived"); archivedParam != "" {
		archived, err := strconv.ParseBool(archivedParam)
		if err == nil {
			isArchived = &archived
		}
	}

	notes, err := h.noteUsecase.ListNotesByUser(userID, isArchived)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return util.SuccessResponseOK(c, notes)
}

// UpdateNote handles note update
func (h *NoteHandler) UpdateNote(c echo.Context) error {
	userID := c.Get("user_id").(string)
	noteID := c.Param("id")

	var req dto.UpdateNoteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	note, err := h.noteUsecase.UpdateNote(noteID, userID, req.Title, req.Content)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return util.SuccessResponseOK(c, note)
}

// ArchiveNote handles archiving a note
func (h *NoteHandler) ArchiveNote(c echo.Context) error {
	userID := c.Get("user_id").(string)
	noteID := c.Param("id")

	if err := h.noteUsecase.ArchiveNote(noteID, userID); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return util.SuccessResponseOK(c, nil)
}

// UnarchiveNote handles unarchiving a note
func (h *NoteHandler) UnarchiveNote(c echo.Context) error {
	userID := c.Get("user_id").(string)
	noteID := c.Param("id")

	if err := h.noteUsecase.UnarchiveNote(noteID, userID); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return util.SuccessResponseOK(c, nil)
}

// DeleteNote handles note deletion
func (h *NoteHandler) DeleteNote(c echo.Context) error {
	userID := c.Get("user_id").(string)
	noteID := c.Param("id")

	if err := h.noteUsecase.DeleteNote(noteID, userID); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return util.SuccessResponseOK(c, nil)
}

