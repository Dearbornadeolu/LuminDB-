package repository

import "fmt"

func formatValue(val interface{}) interface{} {
	// pgx maps UUID to [16]uint8 array by default.
	// We convert it to standard UUID string format so JSON encoding doesn't turn it into an array of numbers.
	if b, ok := val.([16]uint8); ok {
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	}
	return val
}
