package localization

import "embed"

//go:embed texts/*.yaml
var builtinTexts embed.FS
