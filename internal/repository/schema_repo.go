package repository

import (
	"context"

	"github.com/dearbornadeolu/lumindb/internal/domain"
)

type SchemaRepository struct {
	db *Database
}

func NewSchemaRepository(db *Database) *SchemaRepository {
	return &SchemaRepository{db: db}
}

func (r *SchemaRepository) ListSchemas(ctx context.Context) ([]domain.Schema, error) {
	query := `
		SELECT schema_name 
		FROM information_schema.schemata 
		WHERE schema_name NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		  AND schema_name NOT LIKE 'pg_temp_%'
		  AND schema_name NOT LIKE 'pg_toast_temp_%'
		ORDER BY schema_name;
	`
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schemas []domain.Schema
	for rows.Next() {
		var s domain.Schema
		if err := rows.Scan(&s.Name); err != nil {
			return nil, err
		}
		schemas = append(schemas, s)
	}
	return schemas, nil
}

func (r *SchemaRepository) ListTables(ctx context.Context, schema string) ([]domain.Table, error) {
	query := `
		SELECT table_schema, table_name, table_type 
		FROM information_schema.tables 
		WHERE table_schema = $1 
		ORDER BY table_name;
	`
	rows, err := r.db.Pool.Query(ctx, query, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []domain.Table
	for rows.Next() {
		var t domain.Table
		if err := rows.Scan(&t.Schema, &t.Name, &t.Type); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, nil
}

func (r *SchemaRepository) GetTableColumns(ctx context.Context, schema, table string) ([]domain.Column, error) {
	query := `
		SELECT 
			column_name, data_type, is_nullable, column_default, ordinal_position
		FROM information_schema.columns 
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY ordinal_position;
	`
	rows, err := r.db.Pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []domain.Column
	for rows.Next() {
		var c domain.Column
		var nullableStr string
		if err := rows.Scan(&c.Name, &c.DataType, &nullableStr, &c.DefaultValue, &c.OrdinalPosition); err != nil {
			return nil, err
		}
		c.IsNullable = nullableStr == "YES"
		columns = append(columns, c)
	}
	
	// TODO: PK/FK flags integration
	return columns, nil
}

func (r *SchemaRepository) GetPrimaryKeys(ctx context.Context, schema, table string) ([]string, error) {
	query := `
		SELECT kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu 
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		WHERE tc.constraint_type = 'PRIMARY KEY'
			AND tc.table_schema = $1 
			AND tc.table_name = $2;
	`
	rows, err := r.db.Pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pks []string
	for rows.Next() {
		var pk string
		if err := rows.Scan(&pk); err != nil {
			return nil, err
		}
		pks = append(pks, pk)
	}
	return pks, nil
}

func (r *SchemaRepository) GetForeignKeys(ctx context.Context, schema, table string) ([]domain.ForeignKey, error) {
	query := `
		SELECT 
			tc.constraint_name, kcu.column_name, 
			ccu.table_schema AS foreign_schema, ccu.table_name AS foreign_table, ccu.column_name AS foreign_column
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON tc.constraint_name = ccu.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_schema = $1 
			AND tc.table_name = $2;
	`
	rows, err := r.db.Pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fks []domain.ForeignKey
	for rows.Next() {
		var fk domain.ForeignKey
		if err := rows.Scan(&fk.ConstraintName, &fk.ColumnName, &fk.ForeignSchema, &fk.ForeignTable, &fk.ForeignColumn); err != nil {
			return nil, err
		}
		fks = append(fks, fk)
	}
	return fks, nil
}
