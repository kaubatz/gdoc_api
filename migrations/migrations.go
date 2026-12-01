package migrations

import "embed"

// scripts SQL versionados, embutidos no binário
//
//go:embed *.sql
var FS embed.FS
