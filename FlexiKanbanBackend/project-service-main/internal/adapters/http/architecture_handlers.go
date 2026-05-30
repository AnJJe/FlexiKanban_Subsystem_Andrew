package http

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"project-service-main/internal/app"
	"project-service-main/internal/domain"
)

type ListArchitectureLayersResponse struct {
	Layers []*domain.ArchitectureLayer `json:"layers"`
	Total  int                         `json:"total"`
}

type CreateArchitectureLayerRequest struct {
	UserID      string  `json:"-" swaggerignore:"true"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Source      *string `json:"source,omitempty"`
	Position    *int    `json:"position,omitempty"`
}

type UpdateArchitectureLayerRequest struct {
	UserID      string  `json:"-" swaggerignore:"true"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Source      *string `json:"source,omitempty"`
	Position    *int    `json:"position,omitempty"`
}

type ListArchitectureEntriesResponse struct {
	Entries []*domain.ArchitectureEntry `json:"entries"`
	Total   int                         `json:"total"`
}

type CreateArchitectureEntryRequest struct {
	UserID     string  `json:"-" swaggerignore:"true"`
	LayerID    string  `json:"layer_id"`
	SourceType *string `json:"source_type,omitempty"`
	Excerpt    string  `json:"excerpt"`
	Comment    *string `json:"comment,omitempty"`
}

type UpdateArchitectureEntryRequest struct {
	UserID     string  `json:"-" swaggerignore:"true"`
	LayerID    *string `json:"layer_id,omitempty"`
	Excerpt    *string `json:"excerpt,omitempty"`
	Comment    *string `json:"comment,omitempty"`
	SourceType *string `json:"source_type,omitempty"`
}

// ListArchitectureLayers godoc
// @Summary List architecture layers
// @Description Returns the shared catalog of architecture layers
// @Tags architecture
// @Produce json
// @Success 200 {object} ListArchitectureLayersResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/architecture/layers [get]
func (h *ProjectHandler) ListArchitectureLayers(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	userID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	layers, err := h.ac.ListLayers(r.Context(), userID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, ListArchitectureLayersResponse{Layers: layers, Total: len(layers)})
}

// CreateArchitectureLayer godoc
// @Summary Create architecture layer
// @Description Creates an architecture layer used for task excerpts and template recommendations
// @Tags architecture
// @Accept json
// @Produce json
// @Param layer body CreateArchitectureLayerRequest true "Architecture layer"
// @Success 201 {object} domain.ArchitectureLayer
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/architecture/layers [post]
func (h *ProjectHandler) CreateArchitectureLayer(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	var req CreateArchitectureLayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	layer, err := h.ac.CreateLayer(r.Context(), app.CreateArchitectureLayerInput{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Source:      req.Source,
		Position:    req.Position,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusCreated, layer)
}

// UpdateArchitectureLayer godoc
// @Summary Update architecture layer
// @Description Updates an architecture layer
// @Tags architecture
// @Accept json
// @Produce json
// @Param layerID path string true "Layer ID"
// @Param layer body UpdateArchitectureLayerRequest true "Architecture layer update"
// @Success 200 {object} domain.ArchitectureLayer
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/architecture/layers/{layerID} [put]
func (h *ProjectHandler) UpdateArchitectureLayer(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	layerID, err := parseUUIDParam(chi.URLParam(r, "layerID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	var req UpdateArchitectureLayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	layer, err := h.ac.UpdateLayer(r.Context(), app.UpdateArchitectureLayerInput{
		UserID:      userID,
		LayerID:     layerID,
		Title:       req.Title,
		Description: req.Description,
		Source:      req.Source,
		Position:    req.Position,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, layer)
}

// DeleteArchitectureLayer godoc
// @Summary Delete architecture layer
// @Description Deletes an architecture layer and its derived entries
// @Tags architecture
// @Param layerID path string true "Layer ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/architecture/layers/{layerID} [delete]
func (h *ProjectHandler) DeleteArchitectureLayer(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	layerID, err := parseUUIDParam(chi.URLParam(r, "layerID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	userID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	if err := h.ac.DeleteLayer(r.Context(), userID, layerID); err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListArchitectureEntries godoc
// @Summary List project architecture entries
// @Description Returns architecture excerpts collected for a project
// @Tags architecture
// @Produce json
// @Param id path string true "Project ID"
// @Param user_id query string true "User ID"
// @Param task_id query string false "Task ID"
// @Param layer_id query string false "Layer ID"
// @Param source_type query string false "Source type"
// @Success 200 {object} ListArchitectureEntriesResponse
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/architecture/entries [get]
func (h *ProjectHandler) ListArchitectureEntries(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	layerID, err := parseOptionalQueryUUID(r, "layer_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	taskID, err := parseOptionalQueryUUID(r, "task_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidTaskID.Error())
		return
	}
	userID, err := parseUserIDQuery(r)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	sourceType := optionalQueryString(r, "source_type")

	entries, err := h.ac.ListProjectEntries(r.Context(), app.ListArchitectureEntriesInput{
		ProjectID:  projectID,
		UserID:     userID,
		TaskID:     taskID,
		LayerID:    layerID,
		SourceType: sourceType,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, ListArchitectureEntriesResponse{Entries: entries, Total: len(entries)})
}

// ListTaskArchitectureEntries godoc
// @Summary List task architecture entries
// @Description Returns architecture excerpts linked to one task
// @Tags architecture
// @Produce json
// @Param id path string true "Project ID"
// @Param boardID path string true "Board ID"
// @Param taskID path string true "Task ID"
// @Param user_id query string true "User ID"
// @Param layer_id query string false "Layer ID"
// @Param source_type query string false "Source type"
// @Success 200 {object} ListArchitectureEntriesResponse
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/boards/{boardID}/tasks/{taskID}/architecture/entries [get]
func (h *ProjectHandler) ListTaskArchitectureEntries(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	if _, err := parseUUIDParam(chi.URLParam(r, "boardID")); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
		return
	}
	taskID, err := parseUUIDParam(chi.URLParam(r, "taskID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidTaskID.Error())
		return
	}
	layerID, err := parseOptionalQueryUUID(r, "layer_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	userID, err := parseUserIDQuery(r)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	sourceType := optionalQueryString(r, "source_type")

	entries, err := h.ac.ListProjectEntries(r.Context(), app.ListArchitectureEntriesInput{
		ProjectID:  projectID,
		UserID:     userID,
		TaskID:     &taskID,
		LayerID:    layerID,
		SourceType: sourceType,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, ListArchitectureEntriesResponse{Entries: entries, Total: len(entries)})
}

// CreateTaskArchitectureEntry godoc
// @Summary Create task architecture entry
// @Description Creates an architecture excerpt from task content
// @Tags architecture
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param boardID path string true "Board ID"
// @Param taskID path string true "Task ID"
// @Param entry body CreateArchitectureEntryRequest true "Architecture entry"
// @Success 201 {object} domain.ArchitectureEntry
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/boards/{boardID}/tasks/{taskID}/architecture/entries [post]
func (h *ProjectHandler) CreateTaskArchitectureEntry(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	boardID, err := parseUUIDParam(chi.URLParam(r, "boardID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
		return
	}
	taskID, err := parseUUIDParam(chi.URLParam(r, "taskID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidTaskID.Error())
		return
	}
	var req CreateArchitectureEntryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	layerID, err := parseUUIDParam(strings.TrimSpace(req.LayerID))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	entry, err := h.ac.CreateTaskEntry(r.Context(), app.CreateTaskArchitectureEntryInput{
		ProjectID:  projectID,
		BoardID:    boardID,
		TaskID:     taskID,
		UserID:     userID,
		LayerID:    layerID,
		SourceType: req.SourceType,
		Excerpt:    req.Excerpt,
		Comment:    req.Comment,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// UpdateArchitectureEntry godoc
// @Summary Update architecture entry
// @Description Updates a project architecture entry
// @Tags architecture
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param entryID path string true "Entry ID"
// @Param entry body UpdateArchitectureEntryRequest true "Architecture entry update"
// @Success 200 {object} domain.ArchitectureEntry
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/architecture/entries/{entryID} [put]
func (h *ProjectHandler) UpdateArchitectureEntry(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	entryID, err := parseUUIDParam(chi.URLParam(r, "entryID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureEntryID.Error())
		return
	}
	var req UpdateArchitectureEntryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	if req.SourceType != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidInput.Error())
		return
	}
	layerID, err := parseOptionalUUID(req.LayerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureLayerID.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	entry, err := h.ac.UpdateEntry(r.Context(), app.UpdateArchitectureEntryInput{
		ProjectID: projectID,
		UserID:    userID,
		EntryID:   entryID,
		LayerID:   layerID,
		Excerpt:   req.Excerpt,
		Comment:   req.Comment,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// DeleteArchitectureEntry godoc
// @Summary Delete architecture entry
// @Description Deletes a project architecture entry
// @Tags architecture
// @Param id path string true "Project ID"
// @Param entryID path string true "Entry ID"
// @Param user_id query string true "User ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/architecture/entries/{entryID} [delete]
func (h *ProjectHandler) DeleteArchitectureEntry(w http.ResponseWriter, r *http.Request) {
	if h.ac == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	entryID, err := parseUUIDParam(chi.URLParam(r, "entryID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidArchitectureEntryID.Error())
		return
	}
	userID, err := parseUserIDQuery(r)
	if err != nil {
		writeUserIDError(w, err)
		return
	}

	if err := h.ac.DeleteEntry(r.Context(), projectID, userID, entryID); err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseOptionalQueryUUID(r *http.Request, key string) (*uuid.UUID, error) {
	if r == nil {
		return nil, nil
	}
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func optionalQueryString(r *http.Request, key string) *string {
	if r == nil {
		return nil
	}
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return nil
	}
	return &value
}
