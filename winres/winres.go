// Package winres is ТЯГА's icon. The .syso files beside it (make.sh) put it into the Windows exe,
// with the version: go build links them in with this package.
package winres

import _ "embed"

// Icon is the icon in every size, for the tray, the notifications and the Linux launcher.
//
//go:embed icon.ico
var Icon []byte
