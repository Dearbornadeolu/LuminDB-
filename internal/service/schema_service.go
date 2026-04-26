package service

import (
	"context"

	"github.com/dearbornadeolu/lumindb/internal/cache"
	"github.com/dearbornadeolu/lumindb/internal/config"
	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/dearbornadeolu/lumindb/internal/repository"
)

type SchemaService struct {
	repo  *repository.SchemaRepository
	cache *cache.SchemaCache
	cfg   *config.Config
}

func NewSchemaService(repo *repository.SchemaRepository, cache *cache.SchemaCache, cfg *config.Config) *SchemaService {
	return &SchemaService{
		repo:  repo,
		cache: cache,
		cfg:   cfg,
	}
}

func (s *SchemaService) ListSchemas(ctx context.Context) ([]domain.Schema, error) {
	if !s.cache.IsStale() {
		if schemas := s.cache.GetSchemas(); schemas != nil {
			return schemas, nil
		}
	}

	schemas, err := s.repo.ListSchemas(ctx)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to list schemas", Err: err}
	}

	s.cache.SetSchemas(schemas)
	return schemas, nil
}

func (s *SchemaService) ListTables(ctx context.Context, schema string) ([]domain.Table, error) {
	// Simple caching: if schemas are not stale, we try to get from cache
	if !s.cache.IsStale() {
		if tables, ok := s.cache.GetTables(schema); ok {
			return tables, nil
		}
	}

	tables, err := s.repo.ListTables(ctx, schema)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to list tables", Err: err}
	}

	s.cache.SetTables(schema, tables)
	return tables, nil
}

func (s *SchemaService) GetTableMetadata(ctx context.Context, schema, table string) (*domain.TableMetadata, error) {
	if !s.cache.IsStale() {
		if meta, ok := s.cache.GetTableMetadata(schema, table); ok {
			return meta, nil
		}
	}

	columns, err := s.repo.GetTableColumns(ctx, schema, table)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to get columns", Err: err}
	}

	pks, err := s.repo.GetPrimaryKeys(ctx, schema, table)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to get primary keys", Err: err}
	}

	fks, err := s.repo.GetForeignKeys(ctx, schema, table)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to get foreign keys", Err: err}
	}

	// Map PKs and FKs onto columns
	pkMap := make(map[string]bool)
	for _, pk := range pks {
		pkMap[pk] = true
	}

	fkMap := make(map[string]bool)
	for _, fk := range fks {
		fkMap[fk.ColumnName] = true
	}

	for i := range columns {
		columns[i].IsPrimaryKey = pkMap[columns[i].Name]
		columns[i].IsForeignKey = fkMap[columns[i].Name]
	}

	meta := &domain.TableMetadata{
		Table:       domain.Table{Schema: schema, Name: table}, // Simplified
		Columns:     columns,
		ForeignKeys: fks,
	}

	s.cache.SetTableMetadata(schema, table, meta)
	return meta, nil
}

func (s *SchemaService) Refresh(ctx context.Context) {
	s.cache.Clear()
}
