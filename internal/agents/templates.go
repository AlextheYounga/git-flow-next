package agents

import "embed"

//go:embed templates
var templateFiles embed.FS

// Templates exposes the embedded documentation files to the command layer.
func Templates() embed.FS { return templateFiles }
