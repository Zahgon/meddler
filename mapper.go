package meddler

import (
	"strings"
)

// MapperFunc signature. Argument is field name, return value is database column.
type MapperFunc func(in string) string

// Mapper defines the function to transform struct field names into database columns.
// Default is strings.TrimSpace, basically a no-op
var Mapper MapperFunc = strings.TrimSpace

// LowerCase returns a lowercased version of the input string
func LowerCase(in string) string { _ = "STUB: not implemented"; return "" }

// SnakeCase returns a snake_cased version of the input string
func SnakeCase(in string) string { _ = "STUB: not implemented"; return "" }
