package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/dearbornadeolu/lumindb/internal/service"
)

type SchemaHandler struct {
	service *service.SchemaService
}

func NewSchemaHandler(svc *service.SchemaService) *SchemaHandler {
	return &SchemaHandler{service: svc}
}

func (h *SchemaHandler) ListSchemas(w http.ResponseWriter, r *http.Request) {
	schemas, err := h.service.ListSchemas(r.Context())
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{"data": schemas})
}

func (h *SchemaHandler) ListTables(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	tables, err := h.service.ListTables(r.Context(), schema)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{"data": tables})
}

func (h *SchemaHandler) GetTableMetadata(w http.ResponseWriter, r *http.Request) {
	schema := chi.URLParam(r, "schema")
	table := chi.URLParam(r, "table")
	meta, err := h.service.GetTableMetadata(r.Context(), schema, table)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{"data": meta})
}

func (h *SchemaHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	h.service.Refresh(r.Context())
	h.respondJSON(w, http.StatusOK, map[string]string{"message": "schema cache refreshed"})
}

func (h *SchemaHandler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (h *SchemaHandler) respondError(w http.ResponseWriter, err error) {
	// Simple error responder for now
	h.respondJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
}
