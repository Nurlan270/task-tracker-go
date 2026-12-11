package templates

import "embed"

//go:embed emails/*.html
var EmailsFS embed.FS
