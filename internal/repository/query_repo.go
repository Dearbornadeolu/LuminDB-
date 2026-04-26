package repository

import (
	"context"

	"github.com/dearbornadeolu/lumindb/internal/domain"
)

type QueryRepository struct {
	db *Database
}

func NewQueryRepository(db *Database) *QueryRepository {
	return &QueryRepository{db: db}
}

func (r *QueryRepository) ExecuteRawQuery(ctx context.Context, sql string) (*domain.QueryResult, error) {
	rows, err := r.db.Pool.Query(ctx, sql)
	if err != nil {
		return nil, &domain.AppError{Code: 400, Message: "failed to execute query", Err: err}
	}
	defer rows.Close()

	fieldStyles := rows.FieldDescriptions()
	columns := make([]domain.Column, len(fieldStyles))
	for i, f := range fieldStyles {
		columns[i] = domain.Column{
			Name:     f.Name,
			DataType: "dynamic",
		}
	}

	data := make([]interface{}, 0)

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, &domain.AppError{Code: 500, Message: "failed to scan query results", Err: err}
		}

		rowMap := make(map[string]interface{})
		for i, col := range columns {
			rowMap[col.Name] = formatValue(values[i])
		}
		data = append(data, rowMap)
	}

	if rows.Err() != nil {
		return nil, &domain.AppError{Code: 500, Message: "row error during execution", Err: rows.Err()}
	}

	return &domain.QueryResult{
		Columns: columns,
		Data:    data,
	}, nil
}
