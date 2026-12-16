// Command serve runs a minimal Laravel Go application that renders April UI
// components for the browser check.
package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	april "github.com/yungifez/april-ui-go"
)

//go:embed views
var files embed.FS

func main() {
	views, _ := fs.Sub(files, "views")
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{april.New()},
		Views:    views,
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", func(*web.Request) *web.Response {
					return web.View("poc", nil)
				})
			},
		},
	})
}
