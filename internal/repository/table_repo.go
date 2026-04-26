package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/dearbornadeolu/lumindb/internal/domain"
	"github.com/jackc/pgx/v5"
)

type TableRepository struct {
	db *Database
}

func NewTableRepository(db *Database) *TableRepository {
	return &TableRepository{db: db}
}

func (r *TableRepository) GetRows(ctx context.Context, schema, table string, limit, offset int, sortBy, sortDir string) ([]domain.RowData, int64, error) {
	// Sanitize identifiers
	tableIdent := pgx.Identifier{schema, table}.Sanitize()
	
	// Default sort if none provided
	sortClause := ""
	if sortBy != "" {
		sortClause = fmt.Sprintf("ORDER BY %s %s", pgx.Identifier{sortBy}.Sanitize(), sortDir)
	}

	// Query with total count in same pass using window function
	query := fmt.Sprintf(`
		SELECT *, COUNT(*) OVER() AS total_count_full 
		FROM %s 
		%s
		LIMIT $1 OFFSET $2`, 
		tableIdent, sortClause,
	)

	rows, err := r.db.Pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results := make([]domain.RowData, 0)
	var totalCount int64

	fieldDescriptions := rows.FieldDescriptions()

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, 0, err
		}

		rowData := make(domain.RowData)
		for i, fd := range fieldDescriptions {
			fieldName := fd.Name
			if fieldName == "total_count_full" {
				totalCount = values[i].(int64)
				continue
			}
			rowData[fieldName] = formatValue(values[i])
		}
		results = append(results, rowData)
	}

	return results, totalCount, nil
}

func (r *TableRepository) InsertRow(ctx context.Context, tx pgx.Tx, schema, table string, data map[string]interface{}) error {
	cols := make([]string, 0, len(data))
	vals := make([]interface{}, 0, len(data))
	placeholders := make([]string, 0, len(data))

	i := 1
	for k, v := range data {
		cols = append(cols, pgx.Identifier{k}.Sanitize())
		vals = append(vals, v)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		i++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		pgx.Identifier{schema, table}.Sanitize(),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	_, err := tx.Exec(ctx, query, vals...)
	return err
}

func (r *TableRepository) UpdateRow(ctx context.Context, tx pgx.Tx, schema, table string, pkFilter map[string]interface{}, updates map[string]interface{}) error {
	if len(pkFilter) == 0 {
		return fmt.Errorf("cannot update row: table has no primary key")
	}
	if len(updates) == 0 {
		return fmt.Errorf("cannot update row: no values changed")
	}

	setClauses := make([]string, 0, len(updates))
	whereClauses := make([]string, 0, len(pkFilter))
	args := make([]interface{}, 0, len(updates)+len(pkFilter))

	i := 1
	for k, v := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", pgx.Identifier{k}.Sanitize(), i))
		args = append(args, v)
		i++
	}

	for k, v := range pkFilter {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", pgx.Identifier{k}.Sanitize(), i))
		args = append(args, v)
		i++
	}

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE %s",
		pgx.Identifier{schema, table}.Sanitize(),
		strings.Join(setClauses, ", "),
		strings.Join(whereClauses, " AND "),
	)

	_, err := tx.Exec(ctx, query, args...)
	return err
}

func (r *TableRepository) DeleteRow(ctx context.Context, tx pgx.Tx, schema, table string, pkFilter map[string]interface{}) error {
	if len(pkFilter) == 0 {
		return fmt.Errorf("cannot delete row: table has no primary key")
	}

	whereClauses := make([]string, 0, len(pkFilter))
	args := make([]interface{}, 0, len(pkFilter))

	i := 1
	for k, v := range pkFilter {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", pgx.Identifier{k}.Sanitize(), i))
		args = append(args, v)
		i++
	}

	query := fmt.Sprintf(
		"DELETE FROM %s WHERE %s",
		pgx.Identifier{schema, table}.Sanitize(),
		strings.Join(whereClauses, " AND "),
	)

	_, err := tx.Exec(ctx, query, args...)
	return err
}
