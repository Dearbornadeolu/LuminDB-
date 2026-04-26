package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dearbornadeolu/lumindb/internal/cache"
	"github.com/dearbornadeolu/lumindb/internal/config"
	"github.com/dearbornadeolu/lumindb/internal/handler"
	"github.com/dearbornadeolu/lumindb/internal/repository"
	"github.com/dearbornadeolu/lumindb/internal/server"
	"github.com/dearbornadeolu/lumindb/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Initialize Database
	db, err := repository.NewDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Repositories
	schemaRepo := repository.NewSchemaRepository(db)
	tableRepo := repository.NewTableRepository(db)
	queryRepo := repository.NewQueryRepository(db)

	// Initialize Caches
	schemaCache := cache.NewSchemaCache(time.Duration(cfg.SchemaCacheTTL) * time.Second)

	// Initialize Services
	schemaService := service.NewSchemaService(schemaRepo, schemaCache, cfg)
	tableService := service.NewTableService(tableRepo, db, cfg)
	queryService := service.NewQueryService(queryRepo, tableRepo)

	// Initialize Handlers
	schemaHandler := handler.NewSchemaHandler(schemaService)
	tableHandler := handler.NewTableHandler(tableService)
	queryHandler := handler.NewQueryHandler(queryService)

	// Initialize Server
	srv := server.NewServer(cfg, db, schemaHandler, tableHandler, queryHandler)
	
	// Run server in a goroutine
	go func() {
		if err := srv.Run(); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down gracefully...")
}
