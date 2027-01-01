// Package icon embeds the same artwork used by both launchers.
package icon

import _ "embed"

//go:embed icon.png
var PNG []byte
