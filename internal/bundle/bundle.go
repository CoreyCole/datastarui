// Package bundle embeds a snapshot of the DatastarUI source that the
// datastarui CLI copies into consumer apps, so `datastarui add button` works
// from any directory without a DatastarUI checkout. Pass --source <dir> to
// copy from a checkout instead.
//
// go:embed cannot reach parent directories, so src/ is a committed copy of
// the copyable files. Run `go generate ./internal/bundle` after editing
// components/, utils/, tailwind/, static/css/theme.css or catalog.json;
// TestSnapshotMatchesSource fails when the snapshot is stale.
package bundle

//go:generate go run ./gen

import "embed"

// FS holds src/components, src/utils, src/tailwind, src/static/css/theme.css
// and src/catalog.json.
//
//go:embed all:src
var FS embed.FS
