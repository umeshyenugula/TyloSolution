package migrations

import "embed"

// Files embeds all SQL migration files in execution order.
//
//go:embed *.sql
var Files embed.FS
