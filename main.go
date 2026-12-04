// Command demo runs the Larakit demo, an example admin panel for a small coffee shop.
package main

import (
	"github.com/larakitdev/demo/app"
	laravel "go.laravel.com"
)

func main() { laravel.Run(app.Options()) }
