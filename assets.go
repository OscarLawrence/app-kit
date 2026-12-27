// Package appkit embeds the pinned kits and the agent skill. It lives at the
// repository root because go:embed cannot reach outside the package directory.
package appkit

import "embed"

//go:embed snapshots skills
var Files embed.FS
