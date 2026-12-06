// Package themes lets visitors of the demo try Larakit's eight theme presets from a button in the topbar.
//
// It only changes the look in the visitor's own browser. A real panel picks its preset with Theme.Preset.
package themes

import (
	_ "embed"

	larakit "github.com/larakitdev/larakit-go"
)

//go:embed larakit.json
var manifest []byte

// Plugin creates the plugin. Its browser part is its ui folder, copied to resources/js/larakit/plugins/themes.
func Plugin() *larakit.Plugin {
	return &larakit.Plugin{Manifest: manifest}
}
