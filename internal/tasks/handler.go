package tasks

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"todo-service/internal/auth"
	"todo-service/internal/platform/ctxerr"
	"todo-service/internal/platform/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	useCase *UseCase
}

func NewHandler(useCase *UseCase) *Handler {
	return &Handler{useCase: useCase}
}

type taskResponse struct {
	ID          int64      `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Deadline    *time.Time `json:"deadline"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func taskToResponse(task Task) taskResponse {
	return taskResponse{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Deadline:    task.Deadline,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func tasksToResponse(tasks []Task) []taskResponse {
	res := make([]taskResponse, len(tasks))
	for i, task := range tasks {
		res[i] = taskToResponse(task)
	}
	return res
}

type getTaskResponse struct {
	taskResponse
	Notes []noteResponse `json:"notes"`
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid task id"})
		return
	}

	task, notes, err := h.useCase.GetTaskByID(r.Context(), id, userID)

	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(getTaskResponse{
		taskResponse: taskToResponse(task),
		Notes:        notesToResponse(notes),
	})
}

type listResponse struct {
	Items  []taskResponse `json:"items"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	q := r.URL.Query()
	f := TaskFilter{UserID: userID}
	if s := q.Get("status"); s != "" {
		st := TaskStatus(s)
		if !st.isValid() {
			h.writeError(w, r, ErrInvalidTaskStatus)
			return
		}
		f.Status = &st
	}
	f.Search = q.Get("q")

	p := parsePage(q)

	tasks, total, err := h.useCase.ListTasks(r.Context(), f, p)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(listResponse{
		Items: tasksToResponse(tasks), Total: total, Limit: p.Limit, Offset: p.Offset,
	})
}

type createTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Deadline    *time.Time `json:"deadline"`
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid request body"})
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	task, err := h.useCase.CreateTask(r.Context(), CreateTaskParams{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Deadline:    req.Deadline,
	})

	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(taskToResponse(task))
}

type updateTaskRequest struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Status      *TaskStatus `json:"status"`
	Deadline    **time.Time `json:"deadline"`
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())

	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid task id"})
		return
	}

	var req updateTaskRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid request body"})
		return
	}

	task, err := h.useCase.UpdateTask(r.Context(), UpdateTaskParams{
		ID:          id,
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Deadline:    req.Deadline,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(taskToResponse(task))
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid task id"})
		return
	}

	err = h.useCase.DeleteTask(r.Context(), id, userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type noteResponse struct {
	ID        string    `json:"id"`
	TaskID    int64     `json:"task_id"`
	AuthorID  uuid.UUID `json:"author_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func noteToResponse(note Note) noteResponse {
	return noteResponse{
		ID:        note.ID,
		TaskID:    note.TaskID,
		AuthorID:  note.AuthorID,
		Text:      note.Text,
		CreatedAt: note.CreatedAt,
	}
}

func notesToResponse(notes []Note) []noteResponse {
	res := make([]noteResponse, len(notes))
	for i, note := range notes {
		res[i] = noteToResponse(note)
	}
	return res
}

func (h *Handler) GetNotes(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid task id"})
		return
	}

	notes, err := h.useCase.GetNotesByTaskID(r.Context(), taskID, userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notesToResponse(notes))

}

type addNoteRequest struct {
	Text string `json:"text"`
}

func (h *Handler) AddNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid task id"})
		return
	}

	var req addNoteRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid request body"})
		return
	}

	note, err := h.useCase.AddNote(r.Context(), AddNoteParams{
		TaskID:   taskID,
		AuthorID: userID,
		Text:     req.Text,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(noteToResponse(note))
}

func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	noteID := chi.URLParam(r, "noteId")
	if noteID == "" {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid note id"})
		return
	}

	if err := h.useCase.DeleteNote(r.Context(), noteID, userID); err != nil {
		h.writeError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	ctxerr.SetErr(r.Context(), err)

	var he httpx.Error
	switch {
	case errors.As(err, &he):
		// If it's an httpx.Error, we already have the status code and message set
	case errors.Is(err, ErrTaskNotFound):
		he = httpx.Error{Status: http.StatusNotFound, Msg: "task not found"}
	case errors.Is(err, ErrNoteNotFound):
		he = httpx.Error{Status: http.StatusNotFound, Msg: "note not found"}
	case errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidTaskStatus):
		he = httpx.Error{Status: http.StatusBadRequest, Msg: "validation error"}

	default:
		he = httpx.Error{Status: http.StatusInternalServerError, Msg: "internal server error"}
	}

	w.WriteHeader(he.Status)
	json.NewEncoder(w).Encode(map[string]string{"error": he.Msg})
}

func parsePage(q url.Values) Page {
	limit := atoiDefault(q.Get("limit"), defaultPageLimit)
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	if limit < 1 {
		limit = defaultPageLimit
	}
	offset := atoiDefault(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	return Page{Limit: limit, Offset: offset}
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}
