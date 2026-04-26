package service

import (
	"context"

	"github.com/dearbornadeolu/lumindb/internal/config"
	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/dearbornadeolu/lumindb/internal/repository"
)

type TableService struct {
	repo *repository.TableRepository
	db   *repository.Database
	cfg  *config.Config
}

func NewTableService(repo *repository.TableRepository, db *repository.Database, cfg *config.Config) *TableService {
	return &TableService{repo: repo, db: db, cfg: cfg}
}

func (s *TableService) GetRows(ctx context.Context, schema, table string, page, pageSize int, sortBy, sortDir string) (*domain.PaginatedRows, error) {
	if pageSize > s.cfg.MaxPageSize {
		pageSize = s.cfg.MaxPageSize
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * pageSize

	rows, total, err := s.repo.GetRows(ctx, schema, table, pageSize, offset, sortBy, sortDir)
	if err != nil {
		return nil, &domain.AppError{Code: 500, Message: "failed to fetch rows", Err: err}
	}

	return &domain.PaginatedRows{
		Data:      rows,
		TotalRows: total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

func (s *TableService) InsertRow(ctx context.Context, schema, table string, data map[string]interface{}) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return &domain.AppError{Code: 500, Message: "failed to start transaction", Err: err}
	}
	defer tx.Rollback(ctx)

	if err := s.repo.InsertRow(ctx, tx, schema, table, data); err != nil {
		return &domain.AppError{Code: 500, Message: "failed to insert row", Err: err}
	}

	return tx.Commit(ctx)
}

func (s *TableService) UpdateRow(ctx context.Context, schema, table string, pks map[string]interface{}, updates map[string]interface{}) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return &domain.AppError{Code: 500, Message: "failed to start transaction", Err: err}
	}
	defer tx.Rollback(ctx)

	if err := s.repo.UpdateRow(ctx, tx, schema, table, pks, updates); err != nil {
		return &domain.AppError{Code: 500, Message: "failed to update row", Err: err}
	}

	return tx.Commit(ctx)
}

func (s *TableService) DeleteRow(ctx context.Context, schema, table string, pks map[string]interface{}) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return &domain.AppError{Code: 500, Message: "failed to start transaction", Err: err}
	}
	defer tx.Rollback(ctx)

	if err := s.repo.DeleteRow(ctx, tx, schema, table, pks); err != nil {
		return &domain.AppError{Code: 500, Message: "failed to delete row", Err: err}
	}

	return tx.Commit(ctx)
}
