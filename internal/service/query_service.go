package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"

	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/dearbornadeolu/lumindb/internal/repository"
)

type QueryService struct {
	repo       *repository.QueryRepository
	tableRepo *repository.TableRepository
}

func NewQueryService(repo *repository.QueryRepository, tableRepo *repository.TableRepository) *QueryService {
	return &QueryService{
		repo:       repo,
		tableRepo: tableRepo,
	}
}

func (s *QueryService) ExecuteQuery(ctx context.Context, sql string) (*domain.QueryResult, error) {
	return s.repo.ExecuteRawQuery(ctx, sql)
}

func (s *QueryService) ExportTableToCSV(ctx context.Context, schema, table string, w io.Writer) error {
	// For simplicity in MVP, we get first 10k rows for export. 
	rows, _, err := s.tableRepo.GetRows(ctx, schema, table, 1, 10000, "", "")
	if err != nil {
		return err
	}

	if len(rows) == 0 {
		return nil
	}

	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	// Extract headers from first row
	headers := make([]string, 0)
	firstRow := rows[0]
	for k := range firstRow {
		headers = append(headers, k)
	}

	if err := csvWriter.Write(headers); err != nil {
		return err
	}

	for _, row := range rows {
		record := make([]string, len(headers))
		for i, h := range headers {
			record[i] = fmt.Sprintf("%v", row[h])
		}
		if err := csvWriter.Write(record); err != nil {
			return err
		}
	}

	return nil
}
