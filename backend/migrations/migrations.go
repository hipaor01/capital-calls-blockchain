// Package migrations embeds the SQL migrations in the binaries.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
