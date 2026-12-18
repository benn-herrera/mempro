// Package opencodeplugin carries the source of mempro's opencode plugin, which
// `mempro init` installs.
package opencodeplugin

import _ "embed"

// Source is the plugin's TypeScript source, installed as index.ts.
//
//go:embed index.ts
var Source string
