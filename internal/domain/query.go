package domain

type QueryResult struct {
	Columns []Column      `json:"columns"`
	Data    []interface{} `json:"data"`
}

type QueryRequest struct {
	SQL string `json:"sql"`
}
