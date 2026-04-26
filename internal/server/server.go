package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chi_mw "github.com/go-chi/chi/v5/middleware"

	"github.com/dearbornadeolu/lumindb"
	"github.com/dearbornadeolu/lumindb/internal/config"
	"github.com/dearbornadeolu/lumindb/internal/handler"
	lum_mw "github.com/dearbornadeolu/lumindb/internal/middleware"
	"github.com/dearbornadeolu/lumindb/internal/repository"
)

type Server struct {
	cfg           *config.Config
	db            *repository.Database
	schemaHandler *handler.SchemaHandler
	tableHandler  *handler.TableHandler
	queryHandler  *handler.QueryHandler
	router        *chi.Mux
}

func NewServer(cfg *config.Config, db *repository.Database, schemaH *handler.SchemaHandler, tableH *handler.TableHandler, queryH *handler.QueryHandler) *Server {
	r := chi.NewRouter()

	// Standard Middlewares
	r.Use(chi_mw.RequestID)
	r.Use(chi_mw.RealIP)
	r.Use(chi_mw.Logger)
	r.Use(chi_mw.Recoverer)
	r.Use(chi_mw.Timeout(time.Duration(cfg.QueryTimeout) * time.Second))
	r.Use(lum_mw.BasicAuth(cfg))

	s := &Server{
		cfg:           cfg,
		db:            db,
		schemaHandler: schemaH,
		tableHandler:  tableH,
		queryHandler:  queryH,
		router:        r,
	}

	s.setupRoutes()

	return s
}

func (s *Server) setupRoutes() {
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	s.router.Route("/api/v1", func(r chi.Router) {
		// New Query Console route
		r.Post("/query", s.queryHandler.ExecuteQuery)

		r.Route("/schemas", func(r chi.Router) {
			r.Get("/", s.schemaHandler.ListSchemas)
			r.Post("/refresh", s.schemaHandler.Refresh)
			r.Route("/{schema}", func(r chi.Router) {
				r.Get("/tables", s.schemaHandler.ListTables)
				r.Route("/tables/{table}", func(r chi.Router) {
					r.Get("/", s.schemaHandler.GetTableMetadata)
					r.Get("/rows", s.tableHandler.GetRows)
					r.Get("/export", s.queryHandler.ExportCSV)
					
					// Mutation routes protected by ReadOnly middleware
					r.Group(func(r chi.Router) {
						r.Use(lum_mw.ReadOnly(s.cfg))
						r.Post("/rows", s.tableHandler.InsertRow)
						r.Patch("/rows", s.tableHandler.UpdateRow)
						r.Delete("/rows", s.tableHandler.DeleteRow)
					})
				})
			})
		})
	})
	
	// Serve Static Assets (frontend)
	staticFS := lumindb.GetStaticFiles()
	fileServer := http.FileServer(http.FS(staticFS))

	s.router.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
		// If the file exists in our embedded FS, serve it
		_, err := staticFS.Open(r.URL.Path[1:])
		if r.URL.Path == "/" || err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		// Otherwise serve index.html for SPA routing
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)
	fmt.Printf("LuminDB starting on %s\n", addr)
	return http.ListenAndServe(addr, s.router)
}
