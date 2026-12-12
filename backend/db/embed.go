// Package migrations embeds the goose SQL files into the binaries.
package migrations

import "embed"

//go:embed migrations/*.sql
var FS embed.FS
