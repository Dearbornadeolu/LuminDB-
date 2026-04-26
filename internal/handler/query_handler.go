package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/dearbornadeolu/lumindb/internal/service"
)

type QueryHandler struct {
	service *service.QueryService
}

func NewQueryHandler(service *service.QueryService) *QueryHandler {
	return &QueryHandler{service: service}
}

func (h *QueryHandler) ExecuteQuery(w http.ResponseWriter, r *http.Request) {
	var req domain.QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, &domain.AppError{Code: 400, Message: "invalid query request", Err: err})
		return
	}

	result, err := h.service.ExecuteQuery(r.Context(), req.SQL)
	if err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, result)
}

func (h *QueryHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s_%s_export.csv", schema, table))
	w.WriteHeader(http.StatusOK)

	if err := h.service.ExportTableToCSV(r.Context(), schema, table, w); err != nil {
		// Can't send error after headers are partially sent, but we try as best we can
		// In a real app we'd handle pre-streaming errors better
		return
	}
}

func (h *QueryHandler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(domain.APIResponse{
		Success: status < 400,
		Data:    payload,
	})
}

func (h *QueryHandler) respondError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*domain.AppError)
	if !ok {
		appErr = &domain.AppError{Code: 500, Message: "Internal Server Error", Err: err}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Code)
	json.NewEncoder(w).Encode(domain.APIResponse{
		Success: false,
		Error:   appErr.Message,
	})
}
