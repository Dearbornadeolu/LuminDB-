package domain

type Schema struct {
	Name string `json:"name"`
}

type Table struct {
	Schema      string `json:"schema"`
	Name        string `json:"name"`
	Type        string `json:"type"` // e.g., BASE TABLE, VIEW
	IsMaterialized bool   `json:"isMaterialized"`
}

type Column struct {
	Name             string `json:"name"`
	DataType         string `json:"dataType"`
	IsNullable       bool   `json:"isNullable"`
	DefaultValue     *string `json:"defaultValue"`
	OrdinalPosition  int    `json:"ordinalPosition"`
	IsPrimaryKey     bool   `json:"isPrimaryKey"`
	IsForeignKey     bool   `json:"isForeignKey"`
}

type ForeignKey struct {
	ConstraintName string `json:"constraintName"`
	ColumnName     string `json:"columnName"`
	ForeignSchema  string `json:"foreignSchema"`
	ForeignTable   string `json:"foreignTable"`
	ForeignColumn  string `json:"foreignColumn"`
}

type TableMetadata struct {
	Table       Table        `json:"table"`
	Columns     []Column     `json:"columns"`
	ForeignKeys []ForeignKey `json:"foreignKeys"`
}

type RowData map[string]interface{}

type PaginatedRows struct {
	Data      []RowData `json:"data"`
	TotalRows int64     `json:"totalRows"`
	Page      int       `json:"page"`
	PageSize  int       `json:"pageSize"`
}

type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
