package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/dearbornadeolu/lumindb/internal/config"
)

func BasicAuth(cfg *config.Config) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth if password is not set
			if cfg.AppPassword == "" {
				next.ServeHTTP(w, r)
				return
			}

			user, pass, ok := r.BasicAuth()

			// We only check password for now as per PRD (APP_PASSWORD)
			if !ok || subtle.ConstantTimeCompare([]byte(pass), []byte(cfg.AppPassword)) != 1 {
				// Also allow "admin" or any user since only pass matters
				w.Header().Set("WWW-Authenticate", `Basic realm="LuminDB"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			_ = user // user is ignored in this simple single-password scheme
			next.ServeHTTP(w, r)
		})
	}
}
