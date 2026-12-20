// Package schema holds the SQLite store's schema, embedded in the binary.
package schema

import _ "embed"

// SQL creates every table, index and trigger of a new store.
//
//go:embed schema.sql
var SQL string
