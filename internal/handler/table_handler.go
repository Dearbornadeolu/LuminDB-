package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/dearbornadeolu/lumindb/internal/service"
)

type TableHandler struct {
	service *service.TableService
}

func NewTableHandler(svc *service.TableService) *TableHandler {
	return &TableHandler{service: svc}
}

func (h *TableHandler) GetRows(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	sortBy := r.URL.Query().Get("sortBy")
	sortDir := r.URL.Query().Get("sortDir")
	if sortDir == "" {
		sortDir = "ASC"
	}

	result, err := h.service.GetRows(r.Context(), schema, table, page, pageSize, sortBy, sortDir)
	if err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, result)
}

func (h *TableHandler) InsertRow(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")

	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		h.respondError(w, &domain.AppError{Code: 400, Message: "invalid request body", Err: err})
		return
	}

	if err := h.service.InsertRow(r.Context(), schema, table, data); err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]string{"message": "row inserted successfully"})
}

func (h *TableHandler) UpdateRow(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")

	var payload struct {
		PK      map[string]interface{} `json:"pk"`
		Updates map[string]interface{} `json:"updates"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.respondError(w, &domain.AppError{Code: 400, Message: "invalid request body", Err: err})
		return
	}

	if err := h.service.UpdateRow(r.Context(), schema, table, payload.PK, payload.Updates); err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{"message": "row updated successfully"})
}

func (h *TableHandler) DeleteRow(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")

	var payload struct {
		PK map[string]interface{} `json:"pk"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.respondError(w, &domain.AppError{Code: 400, Message: "invalid request body", Err: err})
		return
	}

	if err := h.service.DeleteRow(r.Context(), schema, table, payload.PK); err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{"message": "row deleted successfully"})
}

func (h *TableHandler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (h *TableHandler) respondError(w http.ResponseWriter, err error) {
	h.respondJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
}
