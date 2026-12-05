// Package themes lets visitors of the demo try Larakit's eight theme presets from a button in the topbar.
//
// It only changes the look in the visitor's own browser. A real panel picks its preset with Theme.Preset.
package themes

import (
	"embed"
	"io/fs"

	larakit "github.com/larakitdev/larakit-go"
)

//go:embed larakit.json
var manifest []byte

//go:embed assets
var assets embed.FS

// Plugin creates the plugin.
func Plugin() *larakit.Plugin {
	files, err := fs.Sub(assets, "assets")
	if err != nil {
		panic(err)
	}
	return &larakit.Plugin{Manifest: manifest, Files: files}
}
