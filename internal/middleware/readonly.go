package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/dearbornadeolu/lumindb/internal/config"
)

func ReadOnly(cfg *config.Config) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.ReadOnly {
				next.ServeHTTP(w, r)
				return
			}

			// Block mutation methods
			if r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodDelete || r.Method == http.MethodPut {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				json.NewEncoder(w).Encode(map[string]string{
					"message": "Write operations are disabled in READ_ONLY mode",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
